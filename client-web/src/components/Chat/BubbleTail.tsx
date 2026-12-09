/**
 * The tail on the last bubble of a sender's block: the bubble's square bottom corner sweeps out in one concave curve into a
 * small hook. One closed path, filled with the bubble colour; its inner edge runs 1px into the bubble (the SVG sits on top of it) so no seam shows, and it casts the same soft shadow as the bubble. A bubble border, when a theme sets
 * `--bubble-border-w`, is stroked along the curve only.
 *
 * Drawn for the end side (own bubbles, left to right); the start side and right-to-left mirror it.
 * Box: 12 x 16, x = -1 is under the bubble, x = 0 its edge, y = 16 its bottom edge.
 */
const SHAPE = 'M-1 0H0C0.2 5.6 2.3 10.7 6.9 13.9C8.4 14.9 9.9 15.6 11.3 15.8C11.6 15.9 11.6 16 11.2 16H-1Z';
const CURVE = 'M0 0C0.2 5.6 2.3 10.7 6.9 13.9C8.4 14.9 9.9 15.6 11.3 15.8';

export function BubbleTail({ own }: { own: boolean }) {
	return (
		<svg
			aria-hidden="true"
			data-bubble-tail=""
			viewBox="-1 0 12 16"
			width="12"
			height="16"
			className={`pointer-events-none absolute bottom-0 overflow-visible ${
				own ? '-end-[11px] fill-message-own rtl:-scale-x-100' : '-start-[11px] -scale-x-100 fill-message-incoming rtl:scale-x-100'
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
