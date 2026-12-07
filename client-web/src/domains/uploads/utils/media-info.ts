/** What can be learned about a media file by letting the browser open it. */
export interface MediaInfo {
	/** Length in seconds (audio and video). */
	duration?: number;
	/** Pixel size (images and video). */
	width?: number;
	height?: number;
}

/** Gives up on a file the browser cannot decode, so sending never waits on it. */
const TIMEOUT_MS = 4000;

/**
 * Reads length and size from an audio, video or image file through an off-screen element.
 *
 * @param file - The file.
 * @param kind - Which element to use.
 * @returns what was found; an empty object when the browser cannot read the file.
 */
export function readMediaInfo(file: Blob, kind: 'audio' | 'video' | 'image'): Promise<MediaInfo> {
	return new Promise((resolve) => {
		const url = URL.createObjectURL(file);
		let done = false;
		const finish = (info: MediaInfo) => {
			if (done) return;
			done = true;
			clearTimeout(timer);
			URL.revokeObjectURL(url);
			resolve(info);
		};
		const timer = setTimeout(() => finish({}), TIMEOUT_MS);
		if (kind === 'image') {
			const img = new Image();
			img.onload = () => finish({ width: img.naturalWidth, height: img.naturalHeight });
			img.onerror = () => finish({});
			img.src = url;
			return;
		}
		const el = document.createElement(kind);
		el.preload = 'metadata';
		el.onloadedmetadata = () => {
			const info: MediaInfo = {};
			if (Number.isFinite(el.duration) && el.duration > 0) info.duration = Math.round(el.duration * 10) / 10;
			if (el instanceof HTMLVideoElement && el.videoWidth) {
				info.width = el.videoWidth;
				info.height = el.videoHeight;
			}
			finish(info);
		};
		el.onerror = () => finish({});
		el.src = url;
	});
}
