import type { Bot } from '../types/bots.types';

/** A top-level bot with the sub-bots it created, for the grouped Bots settings list. */
export interface BotGroup {
	bot: Bot;
	subs: Bot[];
}

/**
 * Groups a flat bot list: every bot without a parent (or whose parent is not in the list) becomes a row, and the
 * sub-bots of a listed parent are nested under it. The order of the list is kept.
 */
export function groupBots(items: Bot[]): BotGroup[] {
	const ids = new Set(items.map((b) => b.id));
	const groups: BotGroup[] = [];
	const byId = new Map<string, BotGroup>();
	for (const bot of items) {
		if (bot.parent_bot_id && ids.has(bot.parent_bot_id)) continue;
		const g: BotGroup = { bot, subs: [] };
		groups.push(g);
		byId.set(bot.id, g);
	}
	for (const bot of items) {
		if (bot.parent_bot_id) byId.get(bot.parent_bot_id)?.subs.push(bot);
	}
	return groups;
}

// Loose on purpose: i18next's TFunction has strict overloads, so both `t` and test stubs must fit.
type Translate = (...args: any[]) => any;

/**
 * The text of the "delete this bot" confirmation. A bot with sub-bots says how many are deleted with it, because
 * deleting a parent removes them too.
 */
export function deleteBotMessage(bot: Pick<Bot, 'username' | 'sub_bot_count'>, t: Translate): string {
	const count = bot.sub_bot_count ?? 0;
	return count > 0
		? t('bots.manage.delete_confirm_subs', { name: bot.username, count })
		: t('bots.manage.delete_confirm', { name: bot.username });
}
