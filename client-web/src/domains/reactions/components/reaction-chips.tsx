import { memo, useState, type ReactNode } from 'react';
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
	/** Chips inside an own bubble sit on the own-message fill and need their own colours (see {@link OWN_CHIP}). */
	tone?: 'own' | 'default';
	/** Shown on the same row at the trailing end (the time and ticks of the message, as in Telegram). */
	trailing?: ReactNode;
}

/**
 * Chips in an own bubble: a translucent fill and a visible edge made from the bubble's own text colour (3:1 against the
 * bubble, tested in reaction-contrast.test.ts); the chip I picked is inverted: solid text colour, bubble colour as text.
 */
const OWN_CHIP = {
	other: 'border-message-own-foreground/60 bg-message-own-foreground/20 text-message-own-foreground hover:bg-message-own-foreground/30 dark:border-message-own-foreground/85 dark:bg-black/20 dark:hover:bg-black/30',
	// Dark themes: solid text colour with the bubble colour as text. Light themes: the theme's primary with its foreground
	// (a near-black pill would be heavy on a light tint).
	mine: 'border-primary bg-primary text-primary-foreground hover:opacity-90 dark:border-message-own-foreground dark:bg-message-own-foreground dark:text-message-own',
};

/** The chips under a message bubble: emoji and count, highlighted when I reacted. Click toggles; hover or long-press lists who reacted. */
export const ReactionChips = memo(function ReactionChips({ reactions, names, onToggle, tone = 'default', trailing }: ReactionChipsProps) {
	const { t } = useTranslation();
	// Chips pop when their count changes; the animation stands still while the page is hidden.
	const visible = usePageVisible();
	return (
		<div className="mt-1.5 flex flex-wrap items-center gap-1.5" role="group" aria-label={t('chat.reactions.title')}>
			{reactions.map((r) => (
				<Chip key={r.emoji} r={r} names={names} onToggle={onToggle} visible={visible} tone={tone} />
			))}
			{trailing && <span className="ms-auto flex select-none items-center gap-1 self-center text-[11px] leading-none">{trailing}</span>}
		</div>
	);
});

function Chip({
	r,
	names,
	onToggle,
	visible,
	tone,
}: {
	r: ReactionSummary;
	names: Record<string, string> | undefined;
	onToggle: (emoji: string) => void;
	visible: boolean;
	tone: 'own' | 'default';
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
						tone === 'own'
							? r.me
								? OWN_CHIP.mine
								: OWN_CHIP.other
							: r.me
							? 'border-primary/40 bg-primary/20 text-link hover:bg-primary/30'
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
