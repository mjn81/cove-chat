import { IconLoader } from '@cove-suite/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { Avatar } from '@/components/Avatar';
import { Button } from '@cove-suite/ui';
import { SearchRow, SearchSectionTitle } from '@/domains/channels/components/search-rows';
import { useChannelStore } from '@/store/store';
import { errorText } from '../hooks/use-bot-interaction';
import { useStartBot } from '../hooks/use-bots';
import type { Bot } from '../types/bots.types';
import { BotBadge } from './bot-badge';

interface BotsExploreProps {
	/** The public bots to list (the search box filters them). */
	bots: Bot[];
	/** The list is being (re)loaded. */
	isFetching: boolean;
	/** Keyboard highlight: the index in `bots`. */
	selectedIndex: number;
	onHover: (index: number) => void;
	/** Opens the bot's profile (a click or Enter on its row). Without it, the row starts the chat like Message. */
	onOpenProfile?: (botId: string) => void;
	/** Called with the DM's channel id once the chat with a bot is open. */
	onOpened: (channelId: string) => void;
}

/**
 * The Bots tab of Explore: public bots with avatar, name, BOT badge, description and command count. Clicking a row
 * (or Enter on it) opens the bot's profile, where its commands and Message are. "Message" on the row starts the chat
 * right away (the server opens or finds the DM and tells the bot, like a Start button).
 */
export function BotsExplore({ bots, isFetching, selectedIndex, onHover, onOpenProfile, onOpened }: BotsExploreProps) {
	const { t } = useTranslation();
	const start = useStartBot();
	const [startingId, setStartingId] = useState<string | null>(null);

	const open = async (bot: Bot) => {
		if (startingId) return;
		setStartingId(bot.id);
		try {
			const res = await start.mutateAsync(bot.id);
			// The DM is new to this client: reload the list so it can be activated.
			await useChannelStore.getState().refreshChannels();
			if (!res.delivered) toast.info(t('bots.explore.offline', { bot: bot.username }));
			onOpened(res.channel_id);
		} catch (err) {
			toast.error(errorText(err, t('bots.composer.failed')));
		} finally {
			setStartingId(null);
		}
	};

	return (
		<div className="flex flex-col gap-1 pb-2">
			<SearchSectionTitle>
				<span>{t('bots.explore.title')}</span>
				{isFetching && <IconLoader className="h-3 w-3 animate-spin text-link" />}
			</SearchSectionTitle>
			{bots.length === 0 && !isFetching && (
				<p className="px-3 py-6 text-center text-sm text-muted-foreground">{t('bots.explore.empty')}</p>
			)}
			<div className="flex flex-col gap-0.5">
				{bots.map((bot, index) => (
					<SearchRow
						key={bot.id}
						selected={selectedIndex === index}
						onClick={() => (onOpenProfile ? onOpenProfile(bot.id) : void open(bot))}
						onHover={() => onHover(index)}
						leading={<Avatar userId={bot.id} avatarId={bot.avatar_id} size={36} />}
						title={
							<>
								{bot.username}
								<BotBadge parent={bot.parent_username} verified={bot.verified} className="ms-1.5 self-center" />
							</>
						}
						subtitle={
							<span title={bot.description || undefined}>
								{t('bots.explore.commands', { count: bot.command_count ?? 0 })}
								{' · '}
								{bot.description || t('bots.explore.no_description')}
							</span>
						}
						trailing={
							<Button
								type="button"
								size="sm"
								className="h-8 shrink-0 px-3 text-xs"
								disabled={startingId === bot.id}
								onClick={(e) => {
									e.stopPropagation();
									void open(bot);
								}}
							>
								{startingId === bot.id ? <IconLoader className="h-3 w-3 animate-spin" /> : t('bots.explore.start')}
							</Button>
						}
					/>
				))}
			</div>
		</div>
	);
}
