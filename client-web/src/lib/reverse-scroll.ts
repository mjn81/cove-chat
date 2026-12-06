/**
 * `scrollToFn` for a TanStack virtualizer whose scroll element is `flex-col-reverse` (the chat feed). There the
 * browser's `scrollTop` is 0 at the bottom and negative towards the top, while the virtualizer counts a positive
 * distance from the bottom. Its default writer passes that distance straight to `scrollTo`, and a positive `top`
 * in a reversed container is clamped to 0, so every scroll correction (made when a row above the viewport turns
 * out taller or shorter than estimated, e.g. after jumping far up) threw the feed back to the newest message.
 *
 * @param offset - Distance from the bottom, as the virtualizer counts it.
 * @param options - `adjustments` is added to the offset; `behavior` is passed on.
 * @param instance - The virtualizer, only its scroll element is used.
 */
export function reverseElementScroll(
	offset: number,
	{ adjustments = 0, behavior }: { adjustments?: number; behavior?: ScrollBehavior },
	instance: { scrollElement: Element | Window | null },
): void {
	const el = instance.scrollElement;
	if (!el || !('scrollTo' in el)) return;
	// `0 - x` keeps a zero offset at +0 (a bare `-0` would be harmless but confusing in logs and assertions).
	el.scrollTo({ top: 0 - (offset + adjustments), behavior });
}
