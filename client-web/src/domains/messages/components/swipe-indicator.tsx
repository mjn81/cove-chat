// guardrail-allow physicalClass: the swipe gesture is physical (left replies, right forwards), so its edges are too.
import { useState } from 'react';
import { CornerUpRight, Reply } from 'lucide-react';

import { swipeAction, SWIPE_THRESHOLD } from '../utils/swipe-reply';

interface SwipeIndicatorProps {
	/** The row's horizontal offset: negative toward the left (reply), positive toward the right (forward). */
	dx: number;
}

/**
 * The strip a message reveals while it is dragged, like an iOS swipe action: a solid, full-height fill that grows
 * edge to edge with the drag (reply on the right edge, forward on the left), with a plain white icon on it. At the
 * threshold the icon gives a small scale bump. When the row springs back the fill shrinks with it. The gesture is
 * physical, so the revealed side always matches the drag direction, in RTL too.
 */
export function SwipeIndicator({ dx }: SwipeIndicatorProps) {
	// Remember the side while the strip shrinks back to nothing, so it collapses toward the same edge.
	const [side, setSide] = useState<'reply' | 'forward'>('reply');
	const wanted = dx === 0 ? side : dx < 0 ? 'reply' : 'forward';
	if (wanted !== side) setSide(wanted);
	const toReply = wanted === 'reply';
	const armed = swipeAction(dx) !== null;
	const Icon = toReply ? Reply : CornerUpRight;
	const progress = Math.min(1, Math.abs(dx) / SWIPE_THRESHOLD);
	return (
		<div
			className="pointer-events-none absolute inset-y-0 z-20 overflow-hidden"
			style={{
				[toReply ? 'right' : 'left']: 0,
				width: Math.abs(dx),
				background: toReply ? 'hsl(var(--swipe-reply))' : 'hsl(var(--swipe-forward))',
				transition: dx === 0 ? 'width 200ms ease-out' : undefined,
			}}
			aria-hidden
			data-testid="swipe-indicator"
			data-side={wanted}
			data-armed={armed ? 'true' : 'false'}
		>
			<div
				className={`absolute inset-y-0 flex items-center justify-center text-overlay-foreground ${toReply ? 'left-0' : 'right-0'}`}
				style={{ width: SWIPE_THRESHOLD }}
			>
				<span
					className="flex transition-transform duration-150 ease-out"
					style={{ opacity: Math.min(1, progress / 0.6), transform: `scale(${armed ? 1.25 : 0.7 + 0.3 * progress})` }}
				>
					<Icon size={20} strokeWidth={2.25} />
				</span>
			</div>
		</div>
	);
}
