/** The bits of `ImageData` the renderer needs, so it runs (and is tested) without a canvas. */
export interface PixelBuffer {
	width: number;
	height: number;
	data: Uint8ClampedArray;
}

/** RGB colour of a theme token, 0-255 per channel. */
export type Paper = readonly [number, number, number];
type Rgb = Paper;

/** 8x8 Bayer matrix, values 0-63: the order cells switch on in an ordered dither. */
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

const clamp01 = (v: number) => Math.min(1, Math.max(0, v));
const bayer = (cx: number, cy: number) => (BAYER8[(cy & 7) * 8 + (cx & 7)] + 0.5) / 64;
const mix = (a: number, b: number, t: number) => a + (b - a) * t;

/** Number of looks a picture goes through: 1-bit, grey dither, colour blocks, fine colour pixels, the photo itself. */
export const STAGE_COUNT = 5;
/** How far the lower part of the picture lags behind the top (0 = the whole picture moves in step). */
const LAG = 0.6;
/** Size in CSS pixels of one block in the four mosaic looks. */
const BLOCKS = [4, 5, 4, 3] as const;
/** Size in CSS pixels of the cells the transition between two looks is dithered in. */
const TRANSITION_CELL = 4;
/** Above 1 keeps mid tones light, so flat bright areas stay mostly paper. */
const TONE_GAMMA = 1.4;

/**
 * Where a row of the picture is in its development: a float from 0 (1-bit) to 4 (the photo). The top leads and the
 * bottom lags, so one horizontal front sweeps down the picture as `progress` goes from 0 to 1.
 *
 * @param progress - 0 to 1.
 * @param y - Row position, 0 (top) to 1 (bottom).
 */
export function stageAt(progress: number, y: number): number {
	return (STAGE_COUNT - 1) * clamp01(clamp01(progress) * (1 + LAG) - clamp01(y) * LAG);
}

type Shade = (r: number, g: number, b: number, bx: number, by: number) => Rgb;

/** Fills `out` with `src` averaged over square blocks, each coloured by `shade`; `gap` pixels of each block show paper. */
function mosaic(src: PixelBuffer, out: PixelBuffer, block: number, shade: Shade, gap: number, paper: Rgb, gapMix: number): void {
	const { width, height } = src;
	const s = src.data;
	const o = out.data;
	for (let by = 0; by < height; by += block) {
		for (let bx = 0; bx < width; bx += block) {
			const bw = Math.min(block, width - bx);
			const bh = Math.min(block, height - by);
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
			const c = shade(sr / n, sg / n, sb / n, bx / block, by / block);
			for (let y = 0; y < bh; y++) {
				let i = ((by + y) * width + bx) * 4;
				for (let x = 0; x < bw; x++, i += 4) {
					const inGap = gap > 0 && block > gap + 1 && (x >= bw - gap || y >= bh - gap);
					o[i] = inGap ? mix(c[0], paper[0], gapMix) : c[0];
					o[i + 1] = inGap ? mix(c[1], paper[1], gapMix) : c[1];
					o[i + 2] = inGap ? mix(c[2], paper[2], gapMix) : c[2];
					o[i + 3] = 255;
				}
			}
		}
	}
}

/**
 * Renders the looks a picture passes through while it uploads, once, so each frame only has to pick between them:
 *
 * 0. 1-bit: small blocks, ink or paper by error diffusion of how dark the block is.
 * 1. Grey: smaller blocks in five levels between paper and ink.
 * 2. Colour blocks with a gap between them, like a pixel grid.
 * 3. Fine colour pixels.
 * 4. The picture itself.
 *
 * @param src - The picture, already scaled to the output size.
 * @param ink - Colour of the darkest level (the theme's text colour).
 * @param paper - Colour of the lightest level (the card).
 * @param scale - Device pixels per CSS pixel; block sizes are multiplied by it.
 * @param firstOnly - Build only the 1-bit look (returned alone).
 */
export function buildStages(src: PixelBuffer, ink: Rgb, paper: Rgb, scale: number, firstOnly = false): PixelBuffer[] {
	const blank = (): PixelBuffer => ({ width: src.width, height: src.height, data: new Uint8ClampedArray(src.data.length) });
	const size = (css: number) => Math.max(1, Math.round(css * scale));
	// Ink goes where the picture is dark when ink is the darker colour, and where it is bright when ink is the lighter one
	// (light text on a dark card), so the picture always reads the right way round.
	const lumOf = (c: Rgb) => 0.299 * c[0] + 0.587 * c[1] + 0.114 * c[2];
	const lightInk = lumOf(ink) > lumOf(paper);
	const rawInk = (r: number, g: number, b: number) => {
		const lum = (0.299 * r + 0.587 * g + 0.114 * b) / 255;
		return lightInk ? lum : 1 - lum;
	};
	// The picture's own tonal range, sampled (5th to 95th percentile), is stretched over the ink scale: the lightest areas
	// stay paper with sparse ink and the darkest fill in, whatever the exposure of the photo, like a photocopy of it.
	const samples: number[] = [];
	const step = Math.max(1, Math.floor(src.data.length / 4 / 20000)) * 4;
	for (let i = 0; i < src.data.length; i += step) samples.push(rawInk(src.data[i], src.data[i + 1], src.data[i + 2]));
	samples.sort((x, y) => x - y);
	const lo = samples[Math.floor(samples.length * 0.05)] ?? 0;
	const hi = samples[Math.floor(samples.length * 0.95)] ?? 1;
	const range = Math.max(0.08, hi - lo);
	const amount = (r: number, g: number, b: number) => clamp01((rawInk(r, g, b) - lo) / range) ** TONE_GAMMA;
	const gap = Math.max(1, Math.round(scale));

	// 1-bit with error diffusion (Floyd-Steinberg) over the block grid: small cells that still read as the photograph.
	const bitBlock = size(BLOCKS[0]);
	const cols = Math.ceil(src.width / bitBlock);
	const rows = Math.ceil(src.height / bitBlock);
	const field = new Float32Array(cols * rows);
	const counts = new Uint16Array(cols * rows);
	for (let y = 0; y < src.height; y++) {
		for (let x = 0; x < src.width; x++) {
			const i = (y * src.width + x) * 4;
			const c = Math.floor(y / bitBlock) * cols + Math.floor(x / bitBlock);
			field[c] += amount(src.data[i], src.data[i + 1], src.data[i + 2]);
			counts[c]++;
		}
	}
	const inked = new Uint8Array(cols * rows);
	for (let c = 0; c < field.length; c++) field[c] /= counts[c] || 1;
	for (let y = 0; y < rows; y++) {
		for (let x = 0; x < cols; x++) {
			const c = y * cols + x;
			const v = field[c];
			const on = v >= 0.5 ? 1 : 0;
			inked[c] = on;
			const err = v - on;
			if (x + 1 < cols) field[c + 1] += (err * 7) / 16;
			if (y + 1 < rows) {
				if (x > 0) field[c + cols - 1] += (err * 3) / 16;
				field[c + cols] += (err * 5) / 16;
				if (x + 1 < cols) field[c + cols + 1] += err / 16;
			}
		}
	}
	const bit = blank();
	mosaic(src, bit, bitBlock, (_r, _g, _b, cx, cy) => (inked[cy * cols + cx] ? ink : paper), 0, paper, 0);
	// The first look alone is cheap enough to build on the page while the rest is made in a worker.
	if (firstOnly) return [bit];

	const grey = blank();
	mosaic(
		src,
		grey,
		size(BLOCKS[1]),
		(r, g, b, cx, cy) => {
			const level = clamp01(Math.floor(amount(r, g, b) * 4 + bayer(cx, cy)) / 4) * 0.92;
			return [mix(paper[0], ink[0], level), mix(paper[1], ink[1], level), mix(paper[2], ink[2], level)];
		},
		0,
		paper,
		0,
	);
	// Colour looks: the gap between pixels is a faint shade of the pixel itself, so it reads as pixels and not as a screen.
	const blocks = blank();
	mosaic(src, blocks, size(BLOCKS[2]), (r, g, b) => [r, g, b], gap, paper, 0.1);
	const fine = blank();
	mosaic(src, fine, size(BLOCKS[3]), (r, g, b) => [r, g, b], gap, paper, 0.05);
	return [bit, grey, blocks, fine, src];
}

/**
 * Composes one frame from the prepared looks: each row takes the look for its development (see {@link stageAt}), and
 * rows between two looks mix them in small ordered-dither cells, which gives the dithered front.
 *
 * @param stages - Output of {@link buildStages}.
 * @param out - Receives the frame; same size as the stages.
 * @param progress - 0 to 1.
 * @param scale - Device pixels per CSS pixel.
 */
export function composeFrame(stages: PixelBuffer[], out: PixelBuffer, progress: number, scale: number): void {
	const { width, height } = out;
	const dst = new Uint32Array(out.data.buffer, out.data.byteOffset, width * height);
	const views = stages.map((st) => new Uint32Array(st.data.buffer, st.data.byteOffset, width * height));
	const cell = Math.max(1, Math.round(TRANSITION_CELL * scale));
	for (let y = 0; y < height; y++) {
		const s = stageAt(progress, height > 1 ? y / (height - 1) : 0);
		const lower = Math.min(STAGE_COUNT - 1, Math.floor(s));
		const frac = s - lower;
		const row = y * width;
		if (frac === 0 || lower >= STAGE_COUNT - 1) {
			dst.set(views[lower].subarray(row, row + width), row);
			continue;
		}
		const cy = Math.floor(y / cell);
		const a = views[lower];
		const b = views[lower + 1];
		for (let x = 0; x < width; x++) dst[row + x] = bayer(Math.floor(x / cell), cy) < frac ? b[row + x] : a[row + x];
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
