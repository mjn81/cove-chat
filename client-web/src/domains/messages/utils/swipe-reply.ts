/** Drag distance (px) at which a swipe commits to its action. */
export const SWIPE_THRESHOLD = 72;
/** The row never follows the finger further than this. */
export const SWIPE_MAX = 104;

export type SwipeAction = 'reply' | 'forward';

/** How far the swipe has progressed toward committing: 0 at rest, 1 at the threshold. */
export function swipeProgress(dx: number): number {
	return Math.min(1, Math.abs(dx) / SWIPE_THRESHOLD);
}

/** Dragging toward the start-of-line side (left) replies, the other way forwards. */
export function swipeAction(dx: number): SwipeAction | null {
	if (dx <= -SWIPE_THRESHOLD) return 'reply';
	if (dx >= SWIPE_THRESHOLD) return 'forward';
	return null;
}

/** The row's offset for a finger offset: 1:1 at first, then rubber-banding so it never runs away from the finger. */
export function swipeOffset(dx: number): number {
	const a = Math.abs(dx);
	const eased = a <= SWIPE_THRESHOLD ? a : SWIPE_THRESHOLD + (a - SWIPE_THRESHOLD) * 0.35;
	return Math.sign(dx) * Math.min(eased, SWIPE_MAX);
}

/** Opacity and scale of the round indicator: it fades in over the first 70% of the drag and grows from 0.6 to 1. */
export function indicatorLook(dx: number): { opacity: number; scale: number } {
	const p = swipeProgress(dx);
	const fade = Math.min(1, p / 0.7);
	return { opacity: fade, scale: 0.6 + 0.4 * p };
}
