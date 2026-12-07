/** The bits of `ImageData` the renderer needs, so it runs (and is tested) without a canvas. */
export interface PixelBuffer {
	width: number;
	height: number;
	data: Uint8ClampedArray;
}

/** RGB colour of the card behind the image: pixels not yet "developed" show it. */
export type Paper = readonly [number, number, number];

/** 8x8 Bayer matrix, values 0-63: the order blocks are revealed in, spread evenly over the picture. */
const BAYER8 = [
	0, 32, 8, 40, 2, 34, 10, 42,
	48, 16, 56, 24, 50, 18, 58, 26,
	12, 44, 4, 36, 14, 46, 6, 38,
	60, 28, 52, 20, 62, 30, 54, 22,
	3, 35, 11, 43, 1, 33, 9, 41,
	51, 19, 59, 27, 49, 17, 57, 25,
	15, 47, 7, 39, 13, 45, 5, 37,
	63, 31, 55, 23, 61, 29, 53, 21,
];

/** Above this progress the picture is shown as is. */
const DONE_AT = 0.97;
const MAX_BLOCK = 24;

const clamp01 = (v: number) => Math.min(1, Math.max(0, v));
const smoothstep = (a: number, b: number, v: number) => {
	const t = clamp01((v - a) / (b - a));
	return t * t * (3 - 2 * t);
};

/**
 * Size in pixels of one block at a given progress: coarse at the start, single pixels near the end.
 *
 * @param progress - 0 to 1.
 */
export function blockSizeFor(progress: number): number {
	const p = clamp01(progress);
	return Math.max(1, Math.round(MAX_BLOCK * (1 - p) ** 1.6));
}

/** Share of blocks that are shown at a given progress. Reaches 1 before the end so the last stretch only sharpens. */
export function revealFraction(progress: number): number {
	return clamp01(clamp01(progress) * 1.5);
}

/** How far the grey blocks have turned to full colour (0 = monochrome, 1 = colour). */
export function colourAmount(progress: number): number {
	return smoothstep(0.25, 0.85, clamp01(progress));
}

/**
 * Draws the "developing" look: the image appears as coarse, dithered, monochrome blocks that shrink and gain colour
 * as `progress` rises, until at the end it is the original.
 *
 * @param src - The image, already scaled to the output size.
 * @param out - Receives the frame; must be the same size as `src`.
 * @param progress - 0 to 1.
 * @param paper - Colour of the pixels that are not shown yet.
 */
export function developFrame(src: PixelBuffer, out: PixelBuffer, progress: number, paper: Paper): void {
	const { width, height } = src;
	const s = src.data;
	const o = out.data;
	if (progress >= DONE_AT) {
		o.set(s);
		return;
	}
	const block = blockSizeFor(progress);
	const reveal = revealFraction(progress);
	const colour = colourAmount(progress);
	const ink = 28;

	for (let by = 0; by < height; by += block) {
		for (let bx = 0; bx < width; bx += block) {
			const bw = Math.min(block, width - bx);
			const bh = Math.min(block, height - by);
			const threshold = BAYER8[((by / block) % 8 | 0) * 8 + ((bx / block) % 8 | 0)] / 64;
			const shown = threshold < reveal;
			let r = paper[0];
			let g = paper[1];
			let b = paper[2];
			if (shown) {
				let sr = 0;
				let sg = 0;
				let sb = 0;
				for (let y = 0; y < bh; y++) {
					let i = ((by + y) * width + bx) * 4;
					for (let x = 0; x < bw; x++, i += 4) {
						sr += s[i];
						sg += s[i + 1];
						sb += s[i + 2];
					}
				}
				const n = bw * bh;
				sr /= n;
				sg /= n;
				sb /= n;
				// Monochrome level: a few steps between ink and paper, nudged by the dither pattern.
				const lum = (0.299 * sr + 0.587 * sg + 0.114 * sb) / 255;
				const nudged = clamp01(lum + (threshold - 0.5) * 0.5 * (1 - colour));
				const level = Math.round(nudged * 3) / 3;
				const grey = (level * (255 - ink)) + ink;
				r = grey + (sr - grey) * colour;
				g = grey + (sg - grey) * colour;
				b = grey + (sb - grey) * colour;
			}
			for (let y = 0; y < bh; y++) {
				let i = ((by + y) * width + bx) * 4;
				for (let x = 0; x < bw; x++, i += 4) {
					o[i] = r;
					o[i + 1] = g;
					o[i + 2] = b;
					o[i + 3] = 255;
				}
			}
		}
	}
}

/** Radius of a grid dot: at rest `base`, swelling towards `base + boost` as the pointer gets close. */
export function dotRadius(distance: number, reach: number, base: number, boost: number): number {
	if (reach <= 0) return base;
	const near = 1 - clamp01(distance / reach);
	return base + boost * near * near;
}

/** Opacity of a grid dot, from `rest` away from the pointer up to 1 right under it. */
export function dotAlpha(distance: number, reach: number, rest: number): number {
	if (reach <= 0) return rest;
	const near = 1 - clamp01(distance / reach);
	return rest + (1 - rest) * near * near;
}
