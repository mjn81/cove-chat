/**
 * The tail on the last bubble of a sender's block, drawn like Telegram's: the bubble's side edge stays straight down to
 * about 10px above the bottom, then a concave curve flares out into a small rounded tip that sits on the bottom line. The
 * tail's underside is not flat: it rises from the tip back into the bubble along a shallow concave line and meets the
 * bubble's own bottom-corner curve (a 22px x 16px ellipse, see bubble-corners.ts) in a soft notch about 10px inside the edge.
 *
 * One closed path, filled with the bubble colour. The SVG sits on top of the bubble, and the part of the path that reaches
 * into the bubble is the same colour so no seam shows; the clip hides its shadow there. It casts the same soft shadow as the
 * bubble. A bubble border, when a theme sets `--bubble-border-w`, is stroked along the outer curve, tip and underside only.
 *
 * Drawn for the end side (own bubbles, left to right); the start side and right-to-left mirror it.
 * Box: 17 x 22, x = 0 is the bubble's side edge (the box starts 10 inside), y = 22 its bottom edge; the tip is 6px outside the
 * edge. Android uses the same path (and the same 22 x 16 bottom corner).
 */
const SHAPE =
	'M-12 0H0V12.2C0 16 1.5 19.1 4.9 20.8C5.5 21.1 6.1 21.2 6.1 21.6C6.1 22 5.7 22 5.2 21.85C0 20.5 -5 19.7 -10 19.4Z';
const CURVE = 'M0 12.2C0 16 1.5 19.1 4.9 20.8C5.5 21.1 6.1 21.2 6.1 21.6C6.1 22 5.7 22 5.2 21.85C0 20.5 -5 19.7 -10 19.4';

export function BubbleTail({ own }: { own: boolean }) {
	return (
		<svg
			aria-hidden="true"
			data-bubble-tail=""
			viewBox="-10 0 17 22"
			width="17"
			height="22"
			className={`pointer-events-none absolute bottom-0 overflow-visible ${
				own ? '-end-[7px] fill-message-own rtl:-scale-x-100' : '-start-[7px] -scale-x-100 fill-message-incoming rtl:scale-x-100'
			}`}
			// On top of the bubble (it hides the bubble's own shadow along the join); its shadow is clipped at the inner edge.
			style={{ filter: 'drop-shadow(var(--bubble-shadow))', clipPath: 'inset(-6px -6px -6px 0)' }}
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
