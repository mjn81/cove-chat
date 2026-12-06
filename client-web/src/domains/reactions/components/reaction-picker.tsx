import { useState } from 'react';
import { Plus, SmilePlus } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import EmojiPicker from '@/components/EmojiPicker';
import { Emoji } from '@/domains/emoji/components/emoji';
import { QUICK_REACTIONS } from '../utils/reactions';

interface ReactionPickerProps {
	/** Called with the chosen emoji: a unicode emoji, or `:name:` for a custom one. */
	onPick: (emoji: string) => void;
	/** Called when the popover opens or closes (the message toolbar stays visible while it is open). */
	onOpenChange?: (open: boolean) => void;
	className?: string;
}

/**
 * The React button of a message: a bar of six common emoji and a "more" button that swaps it for the full emoji
 * picker (custom emoji included).
 */
export function ReactionPicker({ onPick, onOpenChange, className }: ReactionPickerProps) {
	const { t } = useTranslation();
	const [open, setOpen] = useState(false);
	const [more, setMore] = useState(false);

	const change = (next: boolean) => {
		setOpen(next);
		if (!next) setMore(false);
		onOpenChange?.(next);
	};
	const pick = (emoji: string) => {
		change(false);
		onPick(emoji);
	};

	return (
		<Popover open={open} onOpenChange={change}>
			<PopoverTrigger asChild>
				<button
					type="button"
					onClick={(e) => e.stopPropagation()}
					className={className ?? 'p-1.5 hover:bg-accent text-muted-foreground hover:text-foreground transition-colors'}
					title={t('chat.action_react')}
					aria-label={t('chat.action_react')}
				>
					<SmilePlus size={14} />
				</button>
			</PopoverTrigger>
			<PopoverContent
				align="end"
				className={more ? 'w-[min(22rem,calc(100vw-1rem))] p-0 border-0 bg-transparent shadow-none' : 'w-auto p-1.5'}
				onClick={(e) => e.stopPropagation()}
			>
				{more ? (
					<EmojiPicker onSelect={(e) => pick(e.native)} onClickOutside={() => change(false)} />
				) : (
					<div className="flex items-center gap-0.5" role="group" aria-label={t('chat.action_react')}>
						{QUICK_REACTIONS.map((emoji) => (
							<button
								key={emoji}
								type="button"
								onClick={() => pick(emoji)}
								className="flex h-9 w-9 items-center justify-center rounded-md text-xl transition-transform hover:scale-110 hover:bg-accent"
								aria-label={emoji}
							>
								<Emoji char={emoji} size={24} />
							</button>
						))}
						<button
							type="button"
							onClick={() => setMore(true)}
							className="flex h-9 w-9 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
							title={t('chat.reactions.more')}
							aria-label={t('chat.reactions.more')}
						>
							<Plus size={18} />
						</button>
					</div>
				)}
			</PopoverContent>
		</Popover>
	);
}
