import { useState, useEffect, useCallback, memo } from 'react';
import { IconLoader } from '@cove-suite/icons';
import { type Message } from '@/types/api';
import { decryptMessage, getChannelKey, base64ToBytes, onWS } from '@/ws';
import { decryptAndDecompressFile, ensureZstdReady } from '@/utils/file';
import { apiGetFile } from '@/api/client';
import { db } from '@/lib/db';
import { isWails } from '@/utils/wails';
import { RevealFile, SaveFile } from '../../wailsjs/go/main/App';
import { toast } from 'sonner';
import { useTranslation } from 'react-i18next';
import { bytesToBase64 } from '@/ws';
import { useAuthStore } from '@/store/store';
import { useBubble } from '@/domains/messages/components/bubble-context';


import { VoiceBubble } from './File/VoiceBubble';
import { ImageVideoBubble } from './File/ImageVideoBubble';
import { GenericFileBubble } from './File/GenericFileBubble';
import { ThemeFileCard } from '@/domains/themes/components/theme-file-card';
import { isThemeFile } from '@/domains/themes/utils/is-theme-file';
import {
	isAmbiguousImageMime,
	isAnimatedMime,
	MAX_AUTO_OPEN_BYTES,
	SNIFF_BYTES,
	sniffAnimated,
} from '@/domains/gifs/utils/animated';

interface FileBubbleProps {
	msg: Message;
}

interface FileMetadata {
	file_id: string;
	name?: string;
	mime: string;
	size: number;
	duration?: number;
	nonce: string;
	thumb_ciphertext?: string;
	thumb_nonce?: string;
	as_document?: boolean;
	title?: string;
	artist?: string;
	/** A GIF from the GIF picker: opened automatically and shown as a looping animation. */
	gif?: boolean;
}

/** A GIF sent from the picker: small, so it is opened without a tap (the server caps it at 4 MiB). */
/**
 * An animated image (GIF from the picker or from a file, animated WebP, APNG) is small enough to open by itself, so
 * it plays in the feed like a GIF instead of waiting behind a tap as a blurred still.
 */
const isAutoOpenAnimated = (m: FileMetadata) =>
	!m.as_document &&
	(m.gif === true || isAnimatedMime(m.mime)) &&
	m.mime.startsWith('image/') &&
	m.size > 0 &&
	m.size <= MAX_AUTO_OPEN_BYTES;

export const FileBubble = memo(({ msg }: FileBubbleProps) => {
	const bubble = useBubble();
	const { t } = useTranslation();
	const [meta, setMeta] = useState<FileMetadata | null>(null);
	const [thumbUrl, setThumbUrl] = useState<string | null>(null);
	const [isDecrypting, setIsDecrypting] = useState(false);
	const [progress, setProgress] = useState(0);
	const [fullUrl, setFullUrl] = useState<string | null>(null);
	const [waveform, setWaveform] = useState<number[] | null>(null);
	const [error, setError] = useState<string | null>(null);
	// Set once the bytes of a generically typed image (image/webp, image/png) turn out to be animated.
	const [sniffedAnimated, setSniffedAnimated] = useState(false);
	const noteBytes = (mime: string, bytes: Uint8Array) => {
		if (isAmbiguousImageMime(mime) && sniffAnimated(bytes.subarray(0, SNIFF_BYTES))) setSniffedAnimated(true);
	};

	useEffect(() => {
		let currentThumbUrl: string | null = null;

		const loadMeta = async () => {
			const key = getChannelKey(msg.channel_id);
			if (!key) return;

			try {
				const decrypted = await decryptMessage(msg);
				if (decrypted === '[encrypted]' || decrypted === '[decryption failed]')
					return;

				const parsed = JSON.parse(decrypted) as FileMetadata;
				setMeta(parsed);

				// Check IndexedDB cache for already downloaded/opened file
				let hasOpened = false;
				try {
					const cached = await db.getCachedFile(parsed.file_id);
					if (cached) {
						const blob = new Blob([cached.data as any], { type: cached.mime });
						setFullUrl(URL.createObjectURL(blob));
						noteBytes(parsed.mime, cached.data);
						hasOpened = true;
					}
				} catch (cacheErr) {
					console.warn('Failed to load cached file from db:', cacheErr);
				}

				// The sender should not need to download the file they sent; it should come in opened state
				const currentUser = useAuthStore.getState().user;
				const isOwn = currentUser?.id === msg.sender_id;
				if (
					!hasOpened &&
					(isOwn || isAutoOpenAnimated(parsed)) &&
					!parsed.as_document &&
					(parsed.mime.startsWith('image/') || parsed.mime.startsWith('video/'))
				) {
					try {
						const encryptedBuffer = await apiGetFile(parsed.file_id);
						const decrypted = await decryptAndDecompressFile(
							new Uint8Array(encryptedBuffer),
							base64ToBytes(parsed.nonce),
							key,
							false,
						);
						await db.cacheFile(parsed.file_id, decrypted, parsed.mime);
						const blob = new Blob([decrypted as any], { type: parsed.mime });
						setFullUrl(URL.createObjectURL(blob));
						noteBytes(parsed.mime, decrypted);
					} catch (autoErr) {
						console.warn('Auto-opening sender media failed:', autoErr);
					}
				}

				// Prepare thumbnail or waveform if present (and not treated as a raw document)
				if (!parsed.as_document && parsed.thumb_ciphertext && parsed.thumb_nonce) {
					await ensureZstdReady();
					const thumbCipher = base64ToBytes(parsed.thumb_ciphertext);
					const thumbNonce = base64ToBytes(parsed.thumb_nonce);

					const cryptoKey = await crypto.subtle.importKey(
						'raw',
						key.buffer as ArrayBuffer,
						{ name: 'AES-GCM' },
						false,
						['decrypt'],
					);
					const decryptedThumb = await crypto.subtle.decrypt(
						{ name: 'AES-GCM', iv: thumbNonce as any },
						cryptoKey,
						thumbCipher as any,
					);

					if (parsed.mime.startsWith('audio/') || msg.type === 'voice') {
						setWaveform(Array.from(new Uint8Array(decryptedThumb)));
					} else {
						const blob = new Blob([decryptedThumb], { type: 'image/webp' });
						if (currentThumbUrl) URL.revokeObjectURL(currentThumbUrl);
						currentThumbUrl = URL.createObjectURL(blob);
						setThumbUrl(currentThumbUrl);
					}
				}
			} catch (err) {
				console.error('FileBubble error:', err);
				setError(t('files_ui.preview_failed'));
			}
		};

		loadMeta();

		const unsubKey = onWS('channel_key', (payload: any) => {
			if (payload.channel_id === msg.channel_id) {
				loadMeta();
			}
		});

		return () => {
			unsubKey();
			if (currentThumbUrl) URL.revokeObjectURL(currentThumbUrl);
		};
	}, [msg, t]);

	useEffect(() => {
		return () => {
			if (fullUrl) URL.revokeObjectURL(fullUrl);
		};
	}, [fullUrl]);

	const handleDownload = async (e?: React.MouseEvent) => {
		e?.stopPropagation();
		if (!meta || isDecrypting) return;
		setIsDecrypting(true);
		setProgress(0);
		setError(null);

		try {
			let decrypted: Uint8Array;
			const cached = await db.getCachedFile(meta.file_id);
			if (cached) {
				decrypted = cached.data;
			} else {
				const key = getChannelKey(msg.channel_id);
				if (!key) throw new Error('Missing channel key');
				const encryptedBuffer = await apiGetFile(meta.file_id, (pe) => {
					const pct = Math.round((pe.loaded * 100) / pe.total);
					setProgress(pct);
				});

				decrypted = await decryptAndDecompressFile(
					new Uint8Array(encryptedBuffer),
					base64ToBytes(meta.nonce),
					key,
					meta.mime.startsWith('audio/') || msg.type === 'voice',
				);
				await db.cacheFile(meta.file_id, decrypted, meta.mime);
			}

			// If it's an image or video, also update fullUrl so it unblurs (unless it's a raw document)
			if (!meta.as_document && (meta.mime.startsWith('image/') || meta.mime.startsWith('video/'))) {
				if (!fullUrl) {
					const blob = new Blob([decrypted as any], { type: meta.mime });
					setFullUrl(URL.createObjectURL(blob));
					noteBytes(meta.mime, decrypted);
				}
			}

			const blob = new Blob([decrypted as any], { type: meta.mime });
			const filename = meta.name || `file-${meta.file_id.substring(0, 8)}.${meta.mime.split('/')[1] || 'bin'}`;

			if (isWails()) {
				// The shell saves straight into <Downloads>/Cove (no dialog, like Telegram) and returns the final path.
				const savedPath = await SaveFile(filename, bytesToBase64(decrypted as any));
				toast.success(t('downloads.savedTo', { path: 'Downloads/Cove' }), {
					description: filename,
					action: { label: t('downloads.showInFolder'), onClick: () => void RevealFile(savedPath) },
				});
			} else {
				const downloadUrl = URL.createObjectURL(blob);
				const a = document.createElement('a');
				a.href = downloadUrl;
				a.download = filename;
				document.body.appendChild(a);
				a.click();
				document.body.removeChild(a);
				setTimeout(() => URL.revokeObjectURL(downloadUrl), 100);
			}
		} catch (err) {
			console.error('Download error:', err);
			setError(t('files_ui.download_failed'));
		} finally {
			setIsDecrypting(false);
			setProgress(0);
		}
	};

	/**
	 * The decrypted bytes of the file, from the local cache when it was opened before. Used by the theme card, which
	 * validates them before showing anything; it never applies a theme itself.
	 */
	const loadBytes = useCallback(async (): Promise<Uint8Array> => {
		if (!meta) throw new Error('No metadata');
		const cached = await db.getCachedFile(meta.file_id);
		if (cached) return cached.data;
		const key = getChannelKey(msg.channel_id);
		if (!key) throw new Error('Missing channel key');
		const encryptedBuffer = await apiGetFile(meta.file_id);
		const decrypted = await decryptAndDecompressFile(
			new Uint8Array(encryptedBuffer),
			base64ToBytes(meta.nonce),
			key,
			false,
		);
		await db.cacheFile(meta.file_id, decrypted, meta.mime);
		return decrypted;
	}, [meta, msg.channel_id]);

	const handleFullscreen = async (e: React.MouseEvent) => {
		e.stopPropagation();
		if (fullUrl) return;

		if (!meta || isDecrypting) return;
		setIsDecrypting(true);
		setProgress(0);

		try {
			let decrypted: Uint8Array;
			const cached = await db.getCachedFile(meta.file_id);
			if (cached) {
				decrypted = cached.data;
			} else {
				const key = getChannelKey(msg.channel_id);
				if (!key) throw new Error('Missing channel key');
				const encryptedBuffer = await apiGetFile(meta.file_id, (pe) => {
					const pct = Math.round((pe.loaded * 100) / pe.total);
					setProgress(pct);
				});
				decrypted = await decryptAndDecompressFile(
					new Uint8Array(encryptedBuffer),
					base64ToBytes(meta.nonce),
					key,
					meta.mime.startsWith('audio/') || msg.type === 'voice',
				);
				await db.cacheFile(meta.file_id, decrypted, meta.mime);
			}
			const blob = new Blob([decrypted as any], { type: meta.mime });
			const url = URL.createObjectURL(blob);
			setFullUrl(url);
			noteBytes(meta.mime, decrypted);
		} catch (err) {
			console.error('Fullscreen error:', err);
			setError(t('files_ui.load_failed'));
		} finally {
			setIsDecrypting(false);
			setProgress(0);
		}
	};

	if (!meta) {
		return (
			<div className="mt-2 flex items-center gap-2 text-muted-foreground text-sm animate-pulse italic">
				<IconLoader size={14} className="animate-spin" /> {t('chat.decrypting_metadata')}
			</div>
		);
	}

	const isDocument = Boolean(meta.as_document);
	// Audio always gets the player, even when it was attached as a file: a song as a download card is never wanted.
	const isAudio = meta.mime.startsWith('audio/') || msg.type === 'voice';
	const isImage = !isDocument && (meta.mime.startsWith('image/') && !meta.mime.includes('heic'));
	const isVideo = !isDocument && meta.mime.startsWith('video/');

	return (
		<div className={bubble ? 'group/bubble' : 'mt-2 group/bubble max-w-[400px]'}>
			{isAudio ? (
				<VoiceBubble
					meta={meta}
					channelId={msg.channel_id}
					waveform={waveform}
					handleDownload={handleDownload}
					isVoiceNote={msg.type === 'voice'}
				/>
			) : isImage || isVideo ? (
				<ImageVideoBubble
					meta={meta}
					animated={isImage && (meta.gif === true || isAnimatedMime(meta.mime) || sniffedAnimated)}
					thumbUrl={thumbUrl}
					fullUrl={fullUrl}
					isDecrypting={isDecrypting}
					progress={progress}
					handleDownload={handleDownload}
					handleFullscreen={handleFullscreen}
				/>
			) : isThemeFile(meta) ? (
				<ThemeFileCard
					fileName={meta.name || 'theme.covetheme'}
					size={meta.size}
					loadBytes={loadBytes}
					onDownload={() => void handleDownload()}
					downloading={isDecrypting}
				/>
			) : (
				<GenericFileBubble
					meta={meta}
					isDecrypting={isDecrypting}
					progress={progress}
					handleDownload={handleDownload}
					sentAt={msg.sent_at}
				/>
			)}

			{error && <div className="text-destructive text-xs mt-1">{error}</div>}
		</div>
	);
});

FileBubble.displayName = 'FileBubble';
