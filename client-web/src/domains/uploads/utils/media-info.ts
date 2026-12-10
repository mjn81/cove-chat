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
 * A duration that is safe to show and send: finite and positive, otherwise undefined.
 * Recorder output (WebM) often reports Infinity or NaN because its header has no length.
 */
export function cleanDuration(value: number | null | undefined): number | undefined {
	return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : undefined;
}

/**
 * Calls back once the element's real duration is known. Files without a length in the header
 * report Infinity; seeking far past the end makes the browser work the length out.
 */
function whenDurationKnown(el: HTMLMediaElement, done: () => void) {
	if (Number.isFinite(el.duration)) {
		done();
		return;
	}
	const onChange = () => {
		if (!Number.isFinite(el.duration)) return;
		el.removeEventListener('durationchange', onChange);
		el.removeEventListener('timeupdate', onChange);
		done();
	};
	el.addEventListener('durationchange', onChange);
	el.addEventListener('timeupdate', onChange);
	try {
		el.currentTime = 1e101;
	} catch {
		done();
	}
}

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
			whenDurationKnown(el, () => {
				const info: MediaInfo = {};
				const duration = cleanDuration(el.duration);
				if (duration !== undefined) info.duration = Math.round(duration * 10) / 10;
				if (el instanceof HTMLVideoElement && el.videoWidth) {
					info.width = el.videoWidth;
					info.height = el.videoHeight;
				}
				finish(info);
			});
		};
		el.onerror = () => finish({});
		el.src = url;
	});
}
