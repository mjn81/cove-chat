import { useEffect, useRef } from 'react';

import { buildStages, composeFrame, type Paper, type PixelBuffer } from '../utils/dither';
import { buildStagesAsync } from '../utils/repixel-client';

interface DitherCanvasProps {
	src: string;
	/** 0 to 100. */
	progress: number;
	/** Called once the picture has loaded, with its real pixel size. */
	onSize?: (width: number, height: number) => void;
	/** Called once, after the first frame is on the canvas (so a card can stay hidden until it has something to show). */
	onReady?: () => void;
	className?: string;
}

/** Reads a computed CSS colour (comma or `color(srgb ...)` form) as 0-255 channels. */
function toRgb(css: string): Paper {
	const n = css.match(/-?\d*\.?\d+/g)?.map(Number) ?? [];
	if (n.length < 3) return [240, 238, 232];
	return css.startsWith('color(') ? [n[0] * 255, n[1] * 255, n[2] * 255] : [n[0], n[1], n[2]];
}

/**
 * Draws a picture "developing" as it uploads: coarse dithered monochrome blocks at the start, shrinking and turning
 * to colour as `progress` rises. Under reduced motion it fades in instead.
 */
export const DitherCanvas = ({ src, progress, onSize, onReady, className }: DitherCanvasProps) => {
	const ref = useRef<HTMLCanvasElement>(null);
	const img = useRef<HTMLImageElement | null>(null);
	const scaled = useRef<ImageData | null>(null);
	const stages = useRef<PixelBuffer[] | null>(null);
	const colours = useRef<{ ink: Paper; paper: Paper } | null>(null);
	const pixelRatio = useRef(1);
	const firstLook = useRef<{ key: string; buffer: PixelBuffer } | null>(null);
	const output = useRef<ImageData | null>(null);
	const raf = useRef(0);
	const latest = useRef(progress);
	const paintRef = useRef<() => void>(() => {});
	const readyRef = useRef(onReady);
	const announced = useRef(false);
	useEffect(() => {
		readyRef.current = onReady;
	});

	useEffect(() => {
		latest.current = progress;
		paintRef.current();
	}, [progress]);

	useEffect(() => {
		const canvas = ref.current;
		if (!canvas) return;
		const ctx = canvas.getContext('2d', { willReadFrequently: true });
		if (!ctx) return;
		const reduced = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
		let alive = true;

		/** Scales the picture to the canvas, cropping to fill like `object-fit: cover`. */
		const prepare = () => {
			const image = img.current;
			if (!image || !canvas.clientWidth) return;
			const dpr = Math.min(window.devicePixelRatio || 1, 2);
			const w = Math.round(canvas.clientWidth * dpr);
			const h = Math.round(canvas.clientHeight * dpr);
			// Same size as already prepared (the observer also fires for position changes): nothing to redo.
			if (scaled.current && canvas.width === w && canvas.height === h) return;
			canvas.width = w;
			canvas.height = h;
			const scale = Math.max(w / image.naturalWidth, h / image.naturalHeight);
			const dw = image.naturalWidth * scale;
			const dh = image.naturalHeight * scale;
			ctx.drawImage(image, (w - dw) / 2, (h - dh) / 2, dw, dh);
			scaled.current = ctx.getImageData(0, 0, w, h);
			pixelRatio.current = dpr;
			// The looks are rendered once per size and colour pair (see `ensureStages`); frames only choose between them.
			stages.current = null;
			buildKey = '';
			// One output buffer per size, reused by every frame instead of allocating a few MB per progress tick.
			output.current = ctx.createImageData(w, h);
		};

		// The looks are built in a worker, once per size and colour pair; until they arrive the card shows paper.
		let buildKey = '';
		const ensureStages = () => {
			const base = scaled.current;
			if (!base) return null;
			const style = getComputedStyle(canvas);
			const ink = toRgb(style.color);
			const paper = toRgb(style.backgroundColor);
			const key = `${ink}|${paper}|${base.width}x${base.height}`;
			if (key !== buildKey) {
				buildKey = key;
				void buildStagesAsync(base, ink, paper, pixelRatio.current).then((built) => {
					if (!alive || buildKey !== key) return;
					stages.current = built;
					colours.current = { ink, paper };
					paintRef.current();
				});
			}
			return colours.current;
		};

		const announce = () => {
			if (announced.current) return;
			announced.current = true;
			readyRef.current?.();
		};
		const draw = () => {
			const base = scaled.current;
			if (!base) return;
			const p = latest.current / 100;
			if (reduced) {
				ctx.putImageData(base, 0, 0);
				canvas.style.opacity = String(0.25 + 0.75 * p);
				announce();
				return;
			}
			const out = output.current;
			if (!out) return;
			const c = ensureStages();
			if (!c || !stages.current) {
				// The worker has not delivered yet: show the 1-bit look, which is cheap enough to build right here, so the
				// card is never an empty rectangle.
				const style = getComputedStyle(canvas);
				const ink = toRgb(style.color);
				const paper = toRgb(style.backgroundColor);
				if (!firstLook.current || firstLook.current.key !== buildKey) {
					firstLook.current = { key: buildKey, buffer: buildStages(base, ink, paper, pixelRatio.current, true)[0] };
				}
				out.data.set(firstLook.current.buffer.data);
				ctx.putImageData(out, 0, 0);
				announce();
				return;
			}
			composeFrame(stages.current, out, p, pixelRatio.current);
			ctx.putImageData(out, 0, 0);
			announce();
		};
		// Progress can arrive faster than frames: paint at most once per frame, with the newest value.
		paintRef.current = () => {
			if (!raf.current) {
				raf.current = requestAnimationFrame(() => {
					raf.current = 0;
					draw();
				});
			}
		};

		const image = new Image();
		image.onload = () => {
			if (!alive) return;
			img.current = image;
			onSize?.(image.naturalWidth, image.naturalHeight);
			prepare();
			paintRef.current();
		};
		image.src = src;

		const ro = new ResizeObserver(() => {
			prepare();
			paintRef.current();
		});
		ro.observe(canvas);
		return () => {
			alive = false;
			cancelAnimationFrame(raf.current);
			raf.current = 0;
			ro.disconnect();
			img.current = null;
			scaled.current = null;
			stages.current = null;
			firstLook.current = null;
			colours.current = null;
			output.current = null;
			paintRef.current = () => {};
		};
		// onSize is read once, at load.
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [src]);

	return <canvas ref={ref} className={className} style={{ width: '100%', height: '100%' }} aria-hidden />;
};
