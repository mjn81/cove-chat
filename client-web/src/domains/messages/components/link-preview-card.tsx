import { IconPlay } from '@cove-suite/icons';
import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { buildPreview, decodePreview, decryptPreviewImage, firstLink, hasContent, previewMatchesText, type LinkPreview } from '@/lib/link-preview';
import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { fetchPageForReader } from '../hooks/use-link-preview';
import { useLinkPreviewSettings } from '../store/link-preview-settings.store';
import type { FetchedPage } from '../utils/link-preview-fetch';
import { domainOf } from '@/lib/link-extract';
import { isVideoUrl, previewImageLayout } from '../utils/link-preview-layout';
import { safeHref } from '@/lib/markdown';
import { useCryptoStore } from '@/store/crypto.slice';
import { useBubble } from './bubble-context';

interface LinkPreviewCardProps {
	channelId: string;
	/** The message's encrypted `preview` field. */
	blob: string;
	/** The message's decrypted text; the card shows only while its first link is the previewed one. */
	text: string | undefined;
}

/** Decrypts the thumbnail of a preview into an object URL (revoked on unmount); null while loading or on failure. */
function useThumbnail(preview: LinkPreview | null, key: Uint8Array | undefined): string | null {
	const [src, setSrc] = useState<string | null>(null);
	const fileId = preview?.img?.file_id;
	useEffect(() => {
		if (!preview?.img || !key) return;
		let url: string | null = null;
		let cancelled = false;
		void (async () => {
			try {
				const { apiGetFile } = await import('@/api/client'); // lazy: keeps the card cheap to import
				const cipher = await apiGetFile(preview.img!.file_id);
				const bytes = await decryptPreviewImage(new Uint8Array(cipher), preview.img!, key);
				if (cancelled) return;
				url = URL.createObjectURL(new Blob([bytes as BlobPart], { type: 'image/jpeg' }));
				setSrc(url);
			} catch {
				// no thumbnail: the card still shows its text
			}
		})();
		return () => {
			cancelled = true;
			if (url) URL.revokeObjectURL(url);
			setSrc(null);
		};
		// eslint-disable-next-line react-hooks/exhaustive-deps -- keyed on the file, not the object identity
	}, [fileId, key]);
	return src;
}

/**
 * The card under a message: site name, title, description and thumbnail, all read from the sender's encrypted
 * preview. Nothing is fetched from the link itself. Clicking opens the link in a new tab, without referrer or opener.
 */
export const LinkPreviewCard: React.FC<LinkPreviewCardProps> = ({ channelId, blob, text }) => {
	const key = useCryptoStore((s) => s.channelKeys.get(channelId));
	const [preview, setPreview] = useState<LinkPreview | null>(null);
	useEffect(() => {
		let cancelled = false;
		void decodePreview(blob, key).then((p) => {
			if (!cancelled) setPreview(p);
		});
		return () => {
			cancelled = true;
		};
	}, [blob, key]);
	const thumb = useThumbnail(preview, key);

	if (!preview || !previewMatchesText(preview, text)) return null;
	return <PreviewCardView preview={preview} thumb={thumb} />;
};

/**
 * The card itself, Telegram style: a thin accent bar on the leading edge, then site name, title, description and the
 * picture on a very light tint of the accent (theme tokens, no box in a box). A wide picture spans the card; a square
 * or tall one is a small thumbnail on the trailing side. Video sites get a play badge on the picture. Inside a message
 * bubble the bubble is the card: just the accent bar, the text and the picture, with no tinted box of its own.
 */
export const PreviewCardView: React.FC<{ preview: LinkPreview; thumb: string | null }> = ({ preview, thumb }) => {
	const { t } = useTranslation();
	const inBubble = useBubble() !== null;
	const [size, setSize] = useState<{ w: number; h: number } | null>(null);
	const href = safeHref(preview.url);
	if (!href) return null;
	const site = preview.site || domainOf(preview.url);
	const layout = size ? previewImageLayout(size.w, size.h) : 'thumb';
	const video = isVideoUrl(preview.url);
	const image = thumb ? (
		<span className={layout === 'large' ? 'relative mt-2 block overflow-hidden rounded-lg' : 'relative size-16 shrink-0 self-start overflow-hidden rounded-lg'}>
			<img
				src={thumb}
				alt=""
				loading="lazy"
				onLoad={(e) => setSize({ w: e.currentTarget.naturalWidth, h: e.currentTarget.naturalHeight })}
				className={layout === 'large' ? 'block max-h-[220px] w-full object-cover' : 'size-full object-cover'}
			/>
			{video && (
				<span className="absolute inset-0 flex items-center justify-center" data-testid="preview-play">
					<span className="flex size-9 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm">
						<IconPlay size={16} fill="currentColor" className="rtl:-scale-x-100" />
					</span>
				</span>
			)}
		</span>
	) : null;
	return (
		<a
			href={href}
			target="_blank"
			rel="noopener noreferrer nofollow"
			aria-label={t('linkPreview.card_label', { title: preview.title || site })}
			data-testid="link-preview-card"
			data-layout={thumb ? layout : 'text'}
			className={
				inBubble
					? 'relative mt-1 block max-w-[360px] min-w-0 border-s-[3px] border-link ps-2.5 text-start no-underline'
					: 'relative mt-1.5 block max-w-[360px] min-w-0 overflow-hidden rounded-lg bg-primary/[0.07] py-1.5 pe-2.5 ps-3.5 text-start no-underline transition-colors hover:bg-primary/[0.12]'
			}
		>
			{!inBubble && <span aria-hidden className="absolute inset-y-0 start-0 w-[3px] bg-primary" />}
			<span className="flex min-w-0 gap-3">
				<span className="flex min-w-0 flex-1 flex-col gap-0.5">
					<span className={`align-ui-start truncate text-xs font-semibold ${inBubble ? 'text-link' : 'text-primary'}`}>
						<bdi dir="ltr">{site}</bdi>
					</span>
					{preview.title && <span dir="auto" className="align-ui-start line-clamp-2 break-words text-sm font-bold text-foreground">{preview.title}</span>}
					{preview.desc && <span dir="auto" className="align-ui-start line-clamp-3 break-words text-xs font-normal text-foreground/80">{preview.desc}</span>}
				</span>
				{layout === 'thumb' && image}
			</span>
			{layout === 'large' && image}
		</a>
	);
};

/** Slim placeholder while a preview is being fetched. */
const PreviewSkeleton: React.FC = () => (
	<div
		aria-hidden
		data-testid="link-preview-skeleton"
		className="relative mt-1.5 max-w-[360px] animate-pulse overflow-hidden rounded-lg bg-primary/[0.06] py-2 pe-2.5 ps-3.5 motion-reduce:animate-none"
	>
		<span className="absolute inset-y-0 start-0 w-[3px] bg-primary/50" />
		<div className="h-2.5 w-24 rounded bg-primary/20" />
		<div className="mt-2 h-3 w-4/5 rounded bg-foreground/10" />
		<div className="mt-1.5 h-2.5 w-3/5 rounded bg-foreground/10" />
	</div>
);

/**
 * Card for a message that carries no preview of its own (history from before previews, or a sender that could not
 * build one). The reader's app asks the SERVER for the page when the message scrolls into view, and only when the admin
 * enabled that; it never fetches the link from the reader's own device (not even in the desktop app). Nothing is
 * stored or sent back; the picture is shown straight from the response.
 */
export const FetchedLinkPreviewCard: React.FC<{ text: string | undefined }> = ({ text }) => {
	const setting = useLinkPreviewSettings((s) => s.enabled);
	const { data: serverInfo } = useGetServerInfo();
	const serverFetch = serverInfo?.link_preview === true;
	const url = useMemo(() => (text ? firstLink(text) : null), [text]);
	const ref = useRef<HTMLDivElement>(null);
	const [visible, setVisible] = useState(typeof IntersectionObserver === 'undefined');
	// undefined while fetching, null when the fetch found nothing or failed (then nothing is shown).
	const [page, setPage] = useState<FetchedPage | null | undefined>(undefined);
	// Server route only, in the browser and the desktop app alike: fetching a received link on this device would
	// reveal the reader's IP address and read time to whoever wrote the link.
	const enabled = setting && serverFetch && !!url;

	useEffect(() => {
		if (!enabled || visible || !ref.current) return;
		const io = new IntersectionObserver((entries) => {
			if (entries.some((e) => e.isIntersecting)) {
				setVisible(true);
				io.disconnect();
			}
		});
		io.observe(ref.current);
		return () => io.disconnect();
	}, [enabled, visible]);

	useEffect(() => {
		if (!enabled || !visible || !url) return;
		let cancelled = false;
		void fetchPageForReader(url).then((p) => {
			if (!cancelled) setPage(p);
		});
		return () => {
			cancelled = true;
		};
	}, [enabled, visible, url]);

	if (!enabled || !url) return null;
	const preview = page ? buildPreview(url, { site: page.site, title: page.title, desc: page.desc }) : null;
	const thumb = page?.imageBase64 && page.imageMime ? `data:${page.imageMime};base64,${page.imageBase64}` : null;
	return (
		<div ref={ref} data-testid="fetched-link-preview">
			{visible && page === undefined && <PreviewSkeleton />}
			{preview && hasContent(preview) && <PreviewCardView preview={preview} thumb={thumb} />}
		</div>
	);
};
