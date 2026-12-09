/**
 * The tail on the last bubble of a sender's block, fitted numerically to Telegram iOS (client-web/scripts/fit-tail.mjs:
 * the reference screenshot is thresholded to a mask, scaled at 2 px per point, and the control points are optimised until the
 * silhouette matches, binary IoU 0.996, largest outline deviation 0.14pt). The bubble's side edge stays straight down to
 * about 7.5px above the bottom, then curves out into a small rounded tip that sits on the bottom line, 5.8px outside the
 * edge. The underside rises from the tip back into the bubble and meets the bubble's own bottom-corner curve (a 15.61px x
 * 17.82px ellipse, see bubble-corners.ts) about 8px inside the edge, where the two share a tangent.
 *
 * One closed path, filled with the bubble colour. The SVG sits on top of the bubble, and the part of the path that reaches
 * into the bubble is the same colour so no seam shows; the clip hides its shadow there. It casts the same soft shadow as the
 * bubble. A bubble border, when a theme sets `--bubble-border-w`, is stroked along the outer curve, tip and underside only.
 *
 * Drawn for the end side (own bubbles, left to right); the start side and right-to-left mirror it.
 * Box: 19 x 22, x = 0 is the bubble's side edge (the box starts 12 inside), y = 22 its bottom edge. Android uses the same
 * path (and the same 15.61 x 17.82 bottom corner).
 */
const SHAPE =
	'M-14.5 -8H0V14.47C0 16.01 2.34 21.95 5.76 21.97C7.77 21.98 1.62 21.93 0.27 21.74C-7.3 20.69 -5.47 18.17 -8.14 19.83A15.61 17.82 0 0 1 -14.5 21.96Z';
const CURVE = 'M0 14.47C0 16.01 2.34 21.95 5.76 21.97C7.77 21.98 1.62 21.93 0.27 21.74C-7.3 20.69 -5.47 18.17 -8.14 19.83';

export function BubbleTail({ own }: { own: boolean }) {
	return (
		<svg
			aria-hidden="true"
			data-bubble-tail=""
			viewBox="-12 0 19 22"
			width="19"
			height="22"
			className={`pointer-events-none absolute bottom-0 overflow-visible ${
				own ? '-end-[7px] fill-message-own rtl:-scale-x-100' : '-start-[7px] -scale-x-100 fill-message-incoming rtl:scale-x-100'
			}`}
			// On top of the bubble (it hides the bubble's own shadow along the join); its shadow is clipped at the inner edge.
			style={{ filter: 'drop-shadow(var(--bubble-shadow))', clipPath: 'inset(0 -6px -6px 0)' }}
		>
			<path d={SHAPE} />
			<path
				d={CURVE}
				fill="none"
				strokeLinecap="round"
				className={own ? 'stroke-message-own-border' : 'stroke-message-incoming-border'}
				style={{ strokeWidth: 'var(--bubble-border-w, 0)' }}
			/>
		</svg>
	);
}
