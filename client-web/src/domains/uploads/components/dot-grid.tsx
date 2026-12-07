import { useEffect, useRef, type MutableRefObject } from 'react';

import { dotAlpha, dotRadius } from '../utils/dither';
import type { DragPoint } from '../hooks/use-pointer-over';

const SPACING = 10;
const REACH = 120;
const BASE_RADIUS = 0.8;
const BOOST = 2.1;
const REST_ALPHA = 0.16;
/** Pixel ratio cap: a halo of soft dots does not need a 3x backing store. */
const MAX_DPR = 2;

interface DotGridProps {
	/** Latest pointer position relative to the grid (read every frame; never causes a render). */
	point: MutableRefObject<DragPoint | null>;
	/** Whether the halo follows the pointer. The frame loop runs only while this is true. */
	active: boolean;
	className?: string;
}

/**
 * The faint dot texture of the drop card. While a file is dragged over it the dots near the pointer swell and darken
 * into a halo that eases after the pointer. Drawn on a canvas, so a thousand dots cost one paint, and only inside a
 * requestAnimationFrame loop that exists while `active`: at rest the grid is painted once and nothing runs.
 */
export const DotGrid = ({ point, active, className }: DotGridProps) => {
	const canvas = useRef<HTMLCanvasElement>(null);
	const shown = useRef<{ x: number; y: number } | null>(null);
	const paint = useRef<(p: { x: number; y: number } | null) => void>(() => {});

	// Static layer: paint once, repaint on resize.
	useEffect(() => {
		const el = canvas.current;
		if (!el) return;
		const ctx = el.getContext('2d');
		if (!ctx) return;
		let colour = '';
		paint.current = (p) => {
			const dpr = Math.min(window.devicePixelRatio || 1, MAX_DPR);
			const w = el.clientWidth;
			const h = el.clientHeight;
			if (el.width !== Math.round(w * dpr) || el.height !== Math.round(h * dpr)) {
				el.width = Math.round(w * dpr);
				el.height = Math.round(h * dpr);
			}
			ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
			ctx.clearRect(0, 0, w, h);
			if (!colour || !p) colour = getComputedStyle(el).color;
			ctx.fillStyle = colour;
			if (!p) {
				// At rest every dot is the same: one path, one fill.
				ctx.globalAlpha = REST_ALPHA;
				ctx.beginPath();
				for (let y = SPACING / 2; y < h; y += SPACING) {
					for (let x = SPACING / 2; x < w; x += SPACING) {
						ctx.moveTo(x + BASE_RADIUS, y);
						ctx.arc(x, y, BASE_RADIUS, 0, Math.PI * 2);
					}
				}
				ctx.fill();
				ctx.globalAlpha = 1;
				return;
			}
			// Only dots within reach of the pointer differ from rest, so draw the rest in one path and the few near ones singly.
			ctx.globalAlpha = REST_ALPHA;
			ctx.beginPath();
			const near: Array<[number, number, number]> = [];
			for (let y = SPACING / 2; y < h; y += SPACING) {
				for (let x = SPACING / 2; x < w; x += SPACING) {
					const d = Math.hypot(x - p.x, y - p.y);
					if (d >= REACH) {
						ctx.moveTo(x + BASE_RADIUS, y);
						ctx.arc(x, y, BASE_RADIUS, 0, Math.PI * 2);
					} else near.push([x, y, d]);
				}
			}
			ctx.fill();
			for (const [x, y, d] of near) {
				ctx.globalAlpha = dotAlpha(d, REACH, REST_ALPHA);
				ctx.beginPath();
				ctx.arc(x, y, dotRadius(d, REACH, BASE_RADIUS, BOOST), 0, Math.PI * 2);
				ctx.fill();
			}
			ctx.globalAlpha = 1;
		};
		paint.current(shown.current);
		const ro = new ResizeObserver(() => paint.current(shown.current));
		ro.observe(el);
		return () => ro.disconnect();
	}, []);

	// Frame loop: exists only while a drag is over the card.
	useEffect(() => {
		if (!active) {
			if (shown.current) {
				shown.current = null;
				paint.current(null);
			}
			return;
		}
		const reduced = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
		let frame = 0;
		const step = () => {
			const t = point.current;
			if (t?.over) {
				const s = shown.current;
				// Ease towards the pointer so the halo trails it a little; skip the paint once it has arrived.
				const next = !s || reduced ? { x: t.x, y: t.y } : { x: s.x + (t.x - s.x) * 0.28, y: s.y + (t.y - s.y) * 0.28 };
				const moved = !s || Math.hypot(next.x - s.x, next.y - s.y) > 0.05;
				shown.current = next;
				if (moved) paint.current(next);
			} else if (shown.current) {
				shown.current = null;
				paint.current(null);
			}
			frame = requestAnimationFrame(step);
		};
		frame = requestAnimationFrame(step);
		return () => cancelAnimationFrame(frame);
	}, [active, point]);

	return <canvas ref={canvas} aria-hidden className={className} style={{ width: '100%', height: '100%' }} />;
};
