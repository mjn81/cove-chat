import { useEffect, useState } from 'react';

/**
 * Draws the first frame of an animated image to a PNG data URL, so a GIF can be shown paused. Returns null when the
 * image cannot be decoded or there is no canvas (the caller then shows the animation's own first paint).
 */
export function captureStill(src: string): Promise<string | null> {
	return new Promise((resolve) => {
		const img = new Image();
		img.onload = () => {
			try {
				const canvas = document.createElement('canvas');
				canvas.width = img.naturalWidth;
				canvas.height = img.naturalHeight;
				const ctx = canvas.getContext('2d');
				if (!ctx || canvas.width === 0) return resolve(null);
				ctx.drawImage(img, 0, 0);
				resolve(canvas.toDataURL('image/png'));
			} catch {
				resolve(null);
			}
		};
		img.onerror = () => resolve(null);
		img.src = src;
	});
}

/**
 * The still frame of `src` while `paused` is true; null while it is being made or when playing.
 *
 * @param src - Object URL of the animated image, or null.
 * @param paused - True when the animation must not move (reduced motion, not tapped to play).
 */
export function useStillFrame(src: string | null, paused: boolean): string | null {
	const [still, setStill] = useState<{ src: string; url: string | null } | null>(null);
	useEffect(() => {
		if (!src || !paused) return;
		let alive = true;
		void captureStill(src).then((url) => alive && setStill({ src, url }));
		return () => {
			alive = false;
		};
	}, [src, paused]);
	return paused && src && still?.src === src ? still.url : null;
}
