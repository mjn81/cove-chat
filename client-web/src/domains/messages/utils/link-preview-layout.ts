/** How the picture of a link preview is placed: full width under the text, or a small thumbnail beside it. */
export type PreviewImageLayout = 'large' | 'thumb';

/**
 * Wide pictures (a typical og:image) span the card; square or tall ones become a small thumbnail so they do not
 * dominate the message.
 *
 * @param width - Picture width in pixels.
 * @param height - Picture height in pixels.
 */
export function previewImageLayout(width: number, height: number): PreviewImageLayout {
	if (width <= 0 || height <= 0) return 'thumb';
	return width >= 200 && width / height >= 1.4 ? 'large' : 'thumb';
}

const VIDEO_HOSTS = ['youtube.com', 'youtu.be', 'youtube-nocookie.com', 'vimeo.com', 'dailymotion.com', 'twitch.tv', 'tiktok.com'];

/** True for links to video sites, which get a play badge over the picture. */
export function isVideoUrl(url: string): boolean {
	try {
		const host = new URL(url).hostname.toLowerCase().replace(/^www\./, '');
		return VIDEO_HOSTS.some((h) => host === h || host.endsWith(`.${h}`));
	} catch {
		return false;
	}
}
