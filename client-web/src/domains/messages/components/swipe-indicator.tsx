// guardrail-allow physicalClass: the swipe gesture is physical (left replies, right forwards), so its edges are too.
import { forwardRef } from 'react';
import { IconCornerUpRight, IconReply } from '@cove-suite/icons';

import { SWIPE_ICON_CELL, SWIPE_STRIP_WIDTH } from '../utils/swipe-paint';

/**
 * The strip a message reveals while it is dragged, like an iOS swipe action: a solid, full-height fill that slides in
 * from the edge with the drag (reply on the right edge, forward on the left), with a plain white icon on it. It is
 * painted imperatively by `paintSwipe` (through the ref), not from React state, so a drag never re-renders the
 * message. Both icons are in the DOM; the stylesheet shows the one for the side (`data-side`), and the strip rests
 * off the edge, clipped by the row. The gesture is physical, so the revealed side always matches the drag direction,
 * in RTL too.
 */
export const SwipeIndicator = forwardRef<HTMLDivElement>(function SwipeIndicator(_props, ref) {
	return (
		<div
			ref={ref}
			className="swipe-strip pointer-events-none absolute inset-y-0 z-20"
			style={{ width: SWIPE_STRIP_WIDTH, transform: `translate3d(${SWIPE_STRIP_WIDTH}px, 0, 0)` }}
			aria-hidden
			data-testid="swipe-indicator"
			data-side="reply"
			data-armed="false"
		>
			<div className="swipe-strip-icon absolute inset-y-0 flex items-center justify-center text-overlay-foreground" style={{ width: SWIPE_ICON_CELL, opacity: 0 }}>
				<span className="swipe-icon-reply flex">
					<IconReply size={20} strokeWidth={2.25} />
				</span>
				<span className="swipe-icon-forward hidden">
					<IconCornerUpRight size={20} strokeWidth={2.25} />
				</span>
			</div>
		</div>
	);
});
