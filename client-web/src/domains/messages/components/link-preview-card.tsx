import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { buildPreview, decodePreview, decryptPreviewImage, firstLink, hasContent, previewMatchesText, type LinkPreview } from '@/lib/link-preview';
import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { fetchPageForReader } from '../hooks/use-link-preview';
import { useLinkPreviewSettings } from '../store/link-preview-settings.store';
import type { FetchedPage } from '../utils/link-preview-fetch';
import { domainOf } from '@/lib/link-extract';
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

/** The card itself: site name, title, description and an optional thumbnail, linking to the previewed page. */
export const PreviewCardView: React.FC<{ preview: LinkPreview; thumb: string | null }> = ({ preview, thumb }) => {
	const { t } = useTranslation();
	const inBubble = useBubble() !== null;
	const href = safeHref(preview.url);
	if (!href) return null;
	const site = preview.site || domainOf(preview.url);
	return (
		<a
			href={href}
			target="_blank"
			rel="noopener noreferrer nofollow"
			aria-label={t('linkPreview.card_label', { title: preview.title || site })}
			data-testid="link-preview-card"
			className={
				inBubble
					? // The bubble is the card: an accent bar, the text and the picture, no box of its own.
						'mt-1 flex max-w-[360px] min-w-0 gap-3 border-s-[3px] border-link ps-2.5 text-start no-underline'
					: 'mt-1.5 flex max-w-[360px] min-w-0 gap-3 overflow-hidden rounded-lg border-s-4 border-primary/70 bg-black/5 p-2 text-start no-underline hover:bg-black/10 dark:bg-white/5 dark:hover:bg-white/10'
			}
		>
			<span className="flex min-w-0 flex-1 flex-col gap-0.5">
				<span dir="auto" className="align-ui-start truncate text-xs font-medium text-link">{site}</span>
				{preview.title && <span dir="auto" className="align-ui-start line-clamp-2 break-words text-sm font-semibold text-foreground">{preview.title}</span>}
				{preview.desc && <span dir="auto" className="align-ui-start line-clamp-3 break-words text-xs text-muted-foreground">{preview.desc}</span>}
			</span>
			{thumb && <img src={thumb} alt="" loading="lazy" className="size-16 shrink-0 self-center rounded-md object-cover" />}
		</a>
	);
};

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
	const [page, setPage] = useState<FetchedPage | null>(null);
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
			{preview && hasContent(preview) && <PreviewCardView preview={preview} thumb={thumb} />}
		</div>
	);
};
