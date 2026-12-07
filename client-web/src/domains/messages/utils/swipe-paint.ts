import { SWIPE_MAX, SWIPE_THRESHOLD, swipeAction, swipeProgress } from './swipe-reply';

/** How long the row and the strip take to spring back when a drag is released. */
const SPRING_MS = 200;

/**
 * Paints one frame of a swipe straight onto the DOM. A drag fires a pointer event every few milliseconds, and a
 * React state update per event re-rendered the whole message (Markdown, reactions, previews) each time, so the
 * gesture writes `transform` and a few data attributes instead: only the compositor-friendly properties change
 * (transform and opacity), never width or any other layout property.
 *
 * - The row body follows the finger through `translate3d`; its `--swipe-x` variable lets pinned bits counter the offset.
 * - The strip is a fixed-width fill that slides in from the edge: its visible part is as wide as the drag, but only its
 *   `transform` changes. It is the reply colour on the right edge (drag left) and the forward colour on the left.
 * - The icon fades and scales with the progress, with a small bump once releasing would commit.
 *
 * @param body The element that moves with the finger.
 * @param strip The revealed fill (see `SwipeIndicator`); optional.
 * @param dx The row's offset in px: negative to the left (reply), positive to the right (forward); 0 rests.
 * @param animate Spring back with a transition (release) instead of following the finger (drag).
 */
export function paintSwipe(body: HTMLElement | null, strip: HTMLElement | null, dx: number, animate: boolean): void {
	if (body) {
		body.style.transition = animate ? `transform ${SPRING_MS}ms ease-out` : 'none';
		body.style.transform = dx === 0 ? '' : `translate3d(${dx}px, 0, 0)`;
		body.style.setProperty('--swipe-x', `${dx}px`);
		body.dataset.swiping = dx !== 0 && !animate ? 'true' : 'false';
		// A compositor layer only while a finger is down; it is dropped again once the row has sprung back.
		body.style.willChange = dx !== 0 && !animate ? 'transform' : '';
	}
	if (!strip) return;
	// Keep the side while the strip slides back to nothing, so it collapses toward the same edge.
	const side = dx === 0 ? (strip.dataset.side ?? 'reply') : dx < 0 ? 'reply' : 'forward';
	const shown = Math.min(Math.abs(dx), SWIPE_MAX);
	const hidden = SWIPE_MAX - shown;
	strip.dataset.side = side;
	strip.style.willChange = dx !== 0 && !animate ? 'transform' : '';
	strip.dataset.armed = swipeAction(dx) !== null ? 'true' : 'false';
	strip.style.transition = animate ? `transform ${SPRING_MS}ms ease-out` : 'none';
	strip.style.transform = `translate3d(${side === 'reply' ? hidden : -hidden}px, 0, 0)`;
	const icon = strip.firstElementChild as HTMLElement | null;
	if (icon) {
		const p = swipeProgress(dx);
		const armed = strip.dataset.armed === 'true';
		icon.style.opacity = String(Math.min(1, p / 0.6));
		icon.style.transform = `scale(${armed ? 1.25 : 0.7 + 0.3 * p})`;
	}
}

/** Width the strip is laid out at (the icon cell is `SWIPE_THRESHOLD` wide, the rest is fill). */
export const SWIPE_STRIP_WIDTH = SWIPE_MAX;
export const SWIPE_ICON_CELL = SWIPE_THRESHOLD;
