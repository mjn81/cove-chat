/**
 * Corner radii of a bubble, as Telegram Web A sets them (Message.scss:58-61, 197-210, 257-275; radius 15px and 6px from
 * _variables.scss:310-311): 15px everywhere, 6px on the side the bubbles of one sender line up on, where they touch the
 * neighbour above (top) and below (bottom). The last bubble of a block ends in the tail instead: its bottom corner on that
 * side is a 15.61px x 17.82px ellipse (fitted to Telegram iOS, see scripts/fit-tail.mjs) that the tail's underside (see BubbleTail) rises out of, like Telegram's.
 *
 * @param own - Own bubbles line up on the end side, the others on the start side (logical, so right-to-left flips).
 * @param grouped - The bubble continues the block above it.
 * @param tail - The bubble carries the tail, so its bottom corner on that side is the shallow curve.
 */
export function bubbleCorners(own: boolean, grouped: boolean, tail: boolean): string {
	const top = own ? 'rounded-se' : 'rounded-ss';
	const bottom = own ? 'rounded-ee' : 'rounded-es';
	return `rounded-[15px] ${grouped ? `${top}-[6px]` : ''} ${tail ? `${bottom}-[15.61px_17.82px]` : `${bottom}-[6px]`}`;
}
