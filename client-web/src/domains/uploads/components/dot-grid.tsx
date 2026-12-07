import { useEffect, useRef } from 'react';

import { dotAlpha, dotRadius } from '../utils/dither';

const SPACING = 10;
const REACH = 120;
const BASE_RADIUS = 0.8;
const BOOST = 2.1;
const REST_ALPHA = 0.16;

interface DotGridProps {
	/** Pointer position relative to the grid, or null when there is none. */
	pointer: { x: number; y: number } | null;
	className?: string;
}

/**
 * The faint dot texture of the drop card. While a file is dragged over it the dots near the pointer swell and darken
 * into a halo that eases after the pointer. Drawn on a canvas, so a thousand dots cost one paint.
 */
export const DotGrid = ({ pointer, className }: DotGridProps) => {
	const canvas = useRef<HTMLCanvasElement>(null);
	const target = useRef<{ x: number; y: number } | null>(null);
	const shown = useRef<{ x: number; y: number } | null>(null);
	const frame = useRef(0);
	const draw = useRef<() => void>(() => {});

	useEffect(() => {
		const el = canvas.current;
		if (!el) return;
		const ctx = el.getContext('2d');
		if (!ctx) return;
		const reduced = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

		const render = () => {
			const dpr = window.devicePixelRatio || 1;
			const w = el.clientWidth;
			const h = el.clientHeight;
			if (el.width !== Math.round(w * dpr) || el.height !== Math.round(h * dpr)) {
				el.width = Math.round(w * dpr);
				el.height = Math.round(h * dpr);
			}
			ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
			ctx.clearRect(0, 0, w, h);
			ctx.fillStyle = getComputedStyle(el).color;
			const p = shown.current;
			for (let y = SPACING / 2; y < h; y += SPACING) {
				for (let x = SPACING / 2; x < w; x += SPACING) {
					const d = p ? Math.hypot(x - p.x, y - p.y) : Infinity;
					ctx.globalAlpha = p ? dotAlpha(d, REACH, REST_ALPHA) : REST_ALPHA;
					ctx.beginPath();
					ctx.arc(x, y, p ? dotRadius(d, REACH, BASE_RADIUS, BOOST) : BASE_RADIUS, 0, Math.PI * 2);
					ctx.fill();
				}
			}
			ctx.globalAlpha = 1;
		};

		const step = () => {
			const t = target.current;
			const s = shown.current;
			if (!t) {
				shown.current = null;
				render();
				frame.current = 0;
				return;
			}
			if (!s || reduced) shown.current = { ...t };
			else {
				// Ease towards the pointer so the halo trails it a little.
				shown.current = { x: s.x + (t.x - s.x) * 0.28, y: s.y + (t.y - s.y) * 0.28 };
			}
			render();
			const c = shown.current!;
			frame.current = Math.hypot(c.x - t.x, c.y - t.y) > 0.5 ? requestAnimationFrame(step) : 0;
		};

		draw.current = () => {
			if (!frame.current) frame.current = requestAnimationFrame(step);
		};
		draw.current();
		const ro = new ResizeObserver(() => draw.current());
		ro.observe(el);
		return () => {
			ro.disconnect();
			cancelAnimationFrame(frame.current);
			frame.current = 0;
		};
	}, []);

	useEffect(() => {
		target.current = pointer ? { x: pointer.x, y: pointer.y } : null;
		draw.current();
	}, [pointer]);

	return <canvas ref={canvas} aria-hidden className={className} style={{ width: '100%', height: '100%' }} />;
};
