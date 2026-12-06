// guardrail-allow physicalClass: the swipe gesture is physical (left replies, right forwards), so its edges are too.
import { CornerUpRight, Reply } from 'lucide-react';

import { cn } from '@/lib/utils';
import { indicatorLook, swipeAction } from '../utils/swipe-reply';

interface SwipeIndicatorProps {
	/** The finger's horizontal offset: negative toward the left (reply), positive toward the right (forward). */
	dx: number;
}

/**
 * The small round icon a message reveals while it is dragged: reply on the right edge (swipe left), forward on the
 * left edge (swipe right). It fades and scales in with the drag and turns into the accent colour once releasing would
 * commit the action. The gesture direction is physical, so the edges are too (not mirrored in RTL).
 */
export function SwipeIndicator({ dx }: SwipeIndicatorProps) {
	if (dx === 0) return null;
	const toReply = dx < 0;
	const { opacity, scale } = indicatorLook(dx);
	const armed = swipeAction(dx) !== null;
	const Icon = toReply ? Reply : CornerUpRight;
	return (
		<div className="pointer-events-none absolute inset-0 z-0 overflow-hidden" aria-hidden data-testid="swipe-indicator" data-armed={armed ? 'true' : 'false'}>
			<div
				className={cn(
					'absolute top-1/2 flex h-8 w-8 -translate-y-1/2 items-center justify-center rounded-full transition-[background-color,color,box-shadow] duration-150',
					toReply ? 'right-3' : 'left-3',
					armed ? 'bg-primary text-primary-foreground shadow-md' : 'bg-foreground/10 text-foreground/70',
				)}
				style={{ opacity, transform: `translateY(-50%) scale(${armed ? 1.08 : scale})` }}
			>
				<Icon size={16} strokeWidth={2.25} />
			</div>
		</div>
	);
}
