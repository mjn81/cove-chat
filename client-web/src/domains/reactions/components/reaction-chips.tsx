import { memo, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { usePageVisible } from '@/lib/page-activity';
import { useLongPress } from '@/hooks/use-long-press';
import type { ReactionSummary } from '@/types/api';
import { reactorNames } from '../utils/reactions';

interface ReactionChipsProps {
	reactions: ReactionSummary[];
	/** user id to display name (the channel's member names). */
	names: Record<string, string> | undefined;
	/** Called when a chip is clicked: add or remove the user's reaction with that emoji. */
	onToggle: (emoji: string) => void;
}

/** The chips under a message bubble: emoji and count, highlighted when I reacted. Click toggles; hover or long-press lists who reacted. */
export const ReactionChips = memo(function ReactionChips({ reactions, names, onToggle }: ReactionChipsProps) {
	const { t } = useTranslation();
	// Chips pop when their count changes; the animation stands still while the page is hidden.
	const visible = usePageVisible();
	return (
		<div className="mt-1.5 flex flex-wrap items-center gap-1.5" role="group" aria-label={t('chat.reactions.title')}>
			{reactions.map((r) => (
				<Chip key={r.emoji} r={r} names={names} onToggle={onToggle} visible={visible} />
			))}
		</div>
	);
});

function Chip({
	r,
	names,
	onToggle,
	visible,
}: {
	r: ReactionSummary;
	names: Record<string, string> | undefined;
	onToggle: (emoji: string) => void;
	visible: boolean;
}) {
	const { t } = useTranslation();
	const [who, setWho] = useState(false);
	const longPress = useLongPress(() => setWho(true));
	const { names: list, more } = reactorNames(r, names);
	const summary = list.length || more ? [...list, ...(more ? [t('chat.reactions.and_more', { count: more })] : [])].join(', ') : '';

	return (
		<Popover open={who} onOpenChange={setWho}>
			<PopoverTrigger asChild>
				<button
					type="button"
					{...longPress}
					onClick={(e) => {
						e.stopPropagation();
						// A click toggles the reaction; the popover (who reacted) only opens on a long press.
						e.preventDefault();
						onToggle(r.emoji);
					}}
					title={summary}
					aria-pressed={r.me}
					aria-label={t('chat.reactions.chip_label', { emoji: r.emoji, count: r.count })}
					data-mine={r.me ? 'true' : 'false'}
					className={`animate-in fade-in zoom-in-90 inline-flex h-7 select-none items-center gap-1.5 rounded-full border ps-2 pe-2.5 text-[13px] font-medium leading-none outline-none transition-[background-color,border-color,color,transform] duration-150 [font-variant-numeric:lining-nums_tabular-nums] focus-visible:ring-2 focus-visible:ring-ring active:scale-95 ${
						r.me
							? 'border-primary/40 bg-primary/20 text-primary hover:bg-primary/30'
							: 'border-transparent bg-secondary text-foreground/80 hover:bg-accent'
					}`}
				>
					<EmojiText text={r.emoji} em={1.25} />
					{/* Keyed by count so the number re-mounts and pops on every change. */}
					<span
						key={r.count}
						className="animate-in zoom-in-50 duration-200 tabular-nums"
						style={{ animationPlayState: visible ? 'running' : 'paused' }}
					>
						{r.count}
					</span>
				</button>
			</PopoverTrigger>
			<PopoverContent align="start" className="w-auto max-w-64 p-2 text-sm" onClick={(e) => e.stopPropagation()}>
				<div className="mb-1 flex items-center gap-1.5 font-medium">
					<EmojiText text={r.emoji} em={1.2} />
					<span className="tabular-nums text-muted-foreground">{r.count}</span>
				</div>
				<ul className="space-y-0.5">
					{list.map((n, i) => (
						<li key={i} className="truncate">
							{n}
						</li>
					))}
					{more > 0 && <li className="text-muted-foreground">{t('chat.reactions.and_more', { count: more })}</li>}
				</ul>
			</PopoverContent>
		</Popover>
	);
}
