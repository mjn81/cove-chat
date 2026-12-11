import { useTranslation } from 'react-i18next';
import { IconAtSign } from '@cove-suite/icons';

import { Avatar } from '@/components/Avatar';
import { cn } from '@/lib/utils';
import { BotBadge, BotVia } from '@/domains/bots/components/bot-badge';
import type { MentionMember } from '../utils/mention';
import { MENTION_EVERYONE_ID, MENTION_HERE_ID } from '../utils/mention-meta';

interface MentionPopupProps {
	/** Text typed after the `@`. */
	query: string | null;
	members: MentionMember[];
	selectedIndex: number;
	onHover: (index: number) => void;
	onPick: (username: string) => void;
}

/** Floating member list shown above the composer while typing an @mention. */
export const MentionPopup = ({ query, members, selectedIndex, onHover, onPick }: MentionPopupProps) => {
	const { t } = useTranslation();

	return (
		<div
			data-mention-popup
			// Keep focus (and the caret) in the textarea while pressing a suggestion.
			onMouseDown={(e) => e.preventDefault()}
			className="absolute bottom-full start-4 z-[100] mb-2 w-64 overflow-hidden rounded-lg border border-border bg-popover animate-in slide-in-from-bottom-2 duration-150">
			<div className="flex items-center gap-2 border-b border-border p-2 text-xs font-bold uppercase tracking-wider text-muted-foreground">
				<IconAtSign size={14} />
				{t('composer.mention_header', { query: query ?? '' })}
			</div>
			<div className="max-h-60 overflow-y-auto py-1">
				{members.map((m, i) => (
					<button
						key={m.id}
						type="button"
						onClick={() => onPick(m.username)}
						onMouseEnter={() => onHover(i)}
						className={cn(
							'flex w-full items-center gap-3 px-3 py-2 text-start transition-colors',
							i === selectedIndex
								? 'bg-primary text-primary-foreground'
								: 'text-foreground hover:bg-accent',
						)}
					>
						{m.id === MENTION_EVERYONE_ID || m.id === MENTION_HERE_ID ? (
							<>
								<span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/20 text-link">
									<IconAtSign size={14} />
								</span>
								<span className="flex min-w-0 flex-col">
									<span className="font-medium">{m.username}</span>
									<span className="truncate text-[11px] opacity-80">
										{t(m.id === MENTION_EVERYONE_ID ? 'composer.mention_everyone_desc' : 'composer.mention_here_desc')}
									</span>
								</span>
							</>
						) : (
							<>
								<Avatar userId={m.id} size={24} />
								<span className="flex min-w-0 flex-col">
									<span className="flex min-w-0 items-center gap-2">
										<span className="truncate font-medium">{m.username}</span>
										{m.is_bot && <BotBadge parent={m.parent_username} verified={m.verified} hideVia />}
									</span>
									{m.is_bot && m.parent_username && (
										<BotVia parent={m.parent_username} className="max-w-full text-inherit opacity-80" />
									)}
								</span>
							</>
						)}
					</button>
				))}
				{members.length === 0 && (
					<div className="px-4 py-3 text-sm italic text-muted-foreground">{t('composer.no_members')}</div>
				)}
			</div>
		</div>
	);
};
