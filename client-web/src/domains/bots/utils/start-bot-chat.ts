import { toast } from 'sonner';

import i18n from '@/i18n';
import { useChannelStore } from '@/store/store';
import { apiStartBot } from '../api/bots.api';

/**
 * The "Message" action of a bot (profile): asks the server to open or find the DM and tell the bot,
 * reloads the chat list so the new DM is known, and says so when the bot is offline.
 *
 * @returns the DM's channel id, or null when it failed (a toast has been shown).
 */
export async function startBotChat(bot: { id: string; username: string }): Promise<string | null> {
	try {
		const res = await apiStartBot(bot.id);
		// The DM is new to this client: reload the list so it can be activated.
		await useChannelStore.getState().refreshChannels();
		if (!res.delivered) toast.info(i18n.t('bots.explore.offline', { bot: bot.username }));
		return res.channel_id;
	} catch (err) {
		toast.error(err instanceof Error && err.message ? err.message : i18n.t('bots.composer.failed'));
		return null;
	}
}
