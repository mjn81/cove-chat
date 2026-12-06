import * as PopoverPrimitive from '@radix-ui/react-popover';

import { Popover, PopoverContent } from '@/components/ui/popover';
import EmojiPicker from '@/components/EmojiPicker';

interface ReactionMorePickerProps {
	/** Viewport point to open at (where the message menu was). */
	point: { x: number; y: number };
	/** Called with the chosen emoji: a unicode emoji, or `:name:` for a custom one. */
	onPick: (emoji: string) => void;
	onClose: () => void;
}

/**
 * The full emoji picker (custom emoji included) opened from the "+" of the message menu's quick strip. It is mounted
 * only while open, anchored to a point rather than to a button, and closes on Esc or an outside click.
 */
export function ReactionMorePicker({ point, onPick, onClose }: ReactionMorePickerProps) {
	return (
		<Popover open onOpenChange={(open) => !open && onClose()}>
			<PopoverPrimitive.Anchor asChild>
				<span aria-hidden className="pointer-events-none fixed h-px w-px" style={{ left: point.x, top: point.y }} />
			</PopoverPrimitive.Anchor>
			<PopoverContent
				align="start"
				collisionPadding={8}
				className="w-[min(22rem,calc(100vw-1rem))] border-0 bg-transparent p-0 shadow-none"
				onClick={(e) => e.stopPropagation()}
			>
				<EmojiPicker onSelect={(e) => onPick(e.native)} onClickOutside={onClose} />
			</PopoverContent>
		</Popover>
	);
}
