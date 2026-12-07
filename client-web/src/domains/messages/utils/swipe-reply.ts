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

/** Movement (px) before a drag is classified as horizontal or vertical. */
export const SWIPE_SLOP = 8;

/** A drag counts as a horizontal swipe only when it is clearly more sideways than vertical. */
export function lockAxis(dx: number, dy: number): 'h' | 'v' | null {
	if (Math.abs(dx) <= SWIPE_SLOP && Math.abs(dy) <= SWIPE_SLOP) return null;
	return Math.abs(dx) > Math.abs(dy) * 1.2 ? 'h' : 'v';
}

/** Elements that own their own drag or click: a swipe never starts on them. */
const SWIPE_IGNORE_SELECTOR =
	'a,button,input,textarea,select,video,audio,summary,label,[contenteditable="true"],[role="button"],[role="slider"],[role="link"],[data-no-swipe]';

/** True when a pointer went down on a link, button, media control or other interactive element. */
export function startsOnInteractive(target: EventTarget | null): boolean {
	return target instanceof Element && target.closest(SWIPE_IGNORE_SELECTOR) !== null;
}

/** True when the user has text selected: a mouse drag that selects text must not also swipe the message. */
export function hasTextSelection(selection: Selection | null | undefined): boolean {
	return !!selection && !selection.isCollapsed && selection.toString().length > 0;
}
