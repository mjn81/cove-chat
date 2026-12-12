import { IconSquareSlash } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';

import { cn } from '@/lib/utils';
import type { ChannelCommand } from '../types/bots.types';
import { usageLine } from '../utils/slash-command';
import { BotBadge } from './bot-badge';

interface SlashPopupProps {
	items: ChannelCommand[];
	selectedIndex: number;
	onHover: (index: number) => void;
	onPick: (command: ChannelCommand) => void;
}

/** Floating command list shown above the composer while typing `/name`. */
export function SlashPopup({ items, selectedIndex, onHover, onPick }: SlashPopupProps) {
	const { t } = useTranslation();
	return (
		<div
			data-slash-popup
			// Keep focus (and the caret) in the textarea while pressing a suggestion.
			onMouseDown={(e) => e.preventDefault()}
			role="listbox"
			aria-label={t('bots.composer.commands')}
			className="absolute bottom-full start-4 z-[100] mb-2 w-96 max-w-[calc(100vw-2rem)] overflow-hidden rounded-lg border border-border bg-popover animate-in slide-in-from-bottom-2 duration-150"
		>
			<div className="flex items-center gap-2 border-b border-border p-2 text-xs font-bold uppercase tracking-wider text-muted-foreground">
				<IconSquareSlash size={14} />
				{t('bots.composer.commands')}
			</div>
			<div className="max-h-60 overflow-y-auto py-1">
				{items.map((c, i) => (
					<button
						key={`${c.bot_id}:${c.name}`}
						type="button"
						role="option"
						aria-selected={i === selectedIndex}
						onClick={() => onPick(c)}
						onMouseEnter={() => onHover(i)}
						// The full text for a description cut after two lines.
						title={`${usageLine(c)}\n${c.bot_username} · ${c.description}`}
						className={cn(
							'flex w-full min-w-0 flex-col items-start gap-0.5 px-3 py-2 text-start transition-colors',
							i === selectedIndex ? 'bg-primary text-primary-foreground' : 'text-foreground hover:bg-accent',
						)}
					>
						<span className="flex w-full min-w-0 items-center gap-2">
							<span dir="ltr" className="min-w-0 flex-1 truncate text-start font-medium">
								{usageLine(c)}
							</span>
							<BotBadge className="ms-auto shrink-0" />
						</span>
						<span
							dir="auto"
							data-testid="slash-description"
							className={cn(
								'line-clamp-2 w-full min-w-0 break-words text-xs [overflow-wrap:anywhere]',
								i === selectedIndex ? 'text-primary-foreground/80' : 'text-muted-foreground',
							)}
						>
							{c.bot_username} · {c.description}
						</span>
					</button>
				))}
			</div>
		</div>
	);
}
