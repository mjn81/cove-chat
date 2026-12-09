import { useRef } from 'react';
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
	const contentRef = useRef<HTMLDivElement>(null);
	return (
		<Popover open onOpenChange={(open) => !open && onClose()}>
			<PopoverPrimitive.Anchor asChild>
				<span aria-hidden className="pointer-events-none fixed h-px w-px" style={{ left: point.x, top: point.y }} />
			</PopoverPrimitive.Anchor>
			<PopoverContent
				ref={contentRef}
				align="start"
				collisionPadding={8}
				side="top"
				sticky="always"
				className="w-[min(22rem,calc(100vw-1rem))] border-0 bg-transparent p-0 shadow-none"
				onClick={(e) => e.stopPropagation()}
				// The picker opens while the context menu that launched it is closing, and Radix hands focus back to the message
				// row at that moment. Radix reads that as "focus left the popover" and would dismiss it a frame after it opened.
				// Outside clicks (pointerdown) and Escape still close it.
				onFocusOutside={(e) => e.preventDefault()}
				// Keyboard focus goes into the picker (its search field); the grid loads lazily, so wait for the field to appear.
				onOpenAutoFocus={(e) => {
					e.preventDefault();
					const content = contentRef.current;
					if (!content) return;
					const focusSearch = () => {
						const input = content.querySelector('input');
						input?.focus({ preventScroll: true });
						return Boolean(input);
					};
					if (focusSearch()) return;
					const observer = new MutationObserver(() => focusSearch() && observer.disconnect());
					observer.observe(content, { childList: true, subtree: true });
					setTimeout(() => observer.disconnect(), 3000);
				}}
				// Nothing is restored on close: the row that opened the menu already took focus back.
				onCloseAutoFocus={(e) => e.preventDefault()}
			>
				<EmojiPicker onSelect={(e) => onPick(e.native)} onClickOutside={onClose} />
			</PopoverContent>
		</Popover>
	);
}
