/**
 * The tail on the last bubble of a sender's block, drawn like Telegram's: the bubble's side edge stays straight down to
 * near the bottom, then one compact concave curve flares out and ends in a small blunt rounded tip, flush with the bottom
 * line. One closed path, filled with the bubble colour; its inner edge runs 1px into the bubble (the SVG sits on top of it) so no seam shows, and it casts the same soft shadow as the bubble. A bubble border, when a theme sets
 * `--bubble-border-w`, is stroked along the curve only.
 *
 * Drawn for the end side (own bubbles, left to right); the start side and right-to-left mirror it.
 * Box: 10 x 20, x = -1 is under the bubble, x = 0 its edge, y = 20 its bottom edge. The tip sits about 8px outside the edge.
 * Android uses the same path.
 */
const SHAPE = 'M-1 0H0C0 8.6 2.4 14.9 7.2 18.3C7.9 18.8 8.5 19.2 8.6 19.5C8.7 19.85 8.4 20 7.9 20H-1Z';
const CURVE = 'M0 0C0 8.6 2.4 14.9 7.2 18.3C7.9 18.8 8.5 19.2 8.6 19.5C8.7 19.85 8.4 20 7.9 20';

export function BubbleTail({ own }: { own: boolean }) {
	return (
		<svg
			aria-hidden="true"
			data-bubble-tail=""
			viewBox="-1 0 10 20"
			width="10"
			height="20"
			className={`pointer-events-none absolute bottom-0 overflow-visible ${
				own ? '-end-[9px] fill-message-own rtl:-scale-x-100' : '-start-[9px] -scale-x-100 fill-message-incoming rtl:scale-x-100'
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
