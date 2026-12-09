import { describe, expect, it } from 'vitest';

import type { Bot } from '../types/bots.types';
import { deleteBotMessage, groupBots } from './sub-bots';

const bot = (id: string, extra: Partial<Bot> = {}): Bot => ({
	id,
	username: id,
	owner_id: 'o',
	public: false,
	disabled: false,
	online: false,
	install_count: 0,
	created_at: '',
	...extra,
});

describe('groupBots', () => {
	it('nests sub-bots under their parent and keeps the order', () => {
		const groups = groupBots([bot('a'), bot('k1', { parent_bot_id: 'a' }), bot('b'), bot('k2', { parent_bot_id: 'a' })]);
		expect(groups.map((g) => g.bot.id)).toEqual(['a', 'b']);
		expect(groups[0].subs.map((s) => s.id)).toEqual(['k1', 'k2']);
		expect(groups[1].subs).toEqual([]);
	});

	it('keeps a sub-bot whose parent is not in the list as its own row', () => {
		const groups = groupBots([bot('k1', { parent_bot_id: 'gone' })]);
		expect(groups.map((g) => g.bot.id)).toEqual(['k1']);
	});
});

describe('deleteBotMessage', () => {
	const t = (k: string, o?: Record<string, unknown>) => `${k}|${o?.name}|${o?.count}`;

	it('uses the plain confirmation for a bot without sub-bots', () => {
		expect(deleteBotMessage({ username: 'a', sub_bot_count: 0 }, t)).toBe('bots.manage.delete_confirm|a|undefined');
		expect(deleteBotMessage({ username: 'a' }, t)).toBe('bots.manage.delete_confirm|a|undefined');
	});

	it('says how many sub-bots are deleted too', () => {
		expect(deleteBotMessage({ username: 'a', sub_bot_count: 2 }, t)).toBe('bots.manage.delete_confirm_subs|a|2');
	});
});
