import { describe, expect, it } from 'vitest';
import type { Message, ReactionSummary } from '@/types/api';
import {
	MAX_REACTIONS_PER_MESSAGE,
	QUICK_REACTIONS,
	applyReactionToPages,
	applyReactionUpdate,
	reactionBlock,
	myReaction,
	reactionToggle,
	reactorNames,
	type ReactionUpdate,
} from './reactions';

const r = (emoji: string, count: number, me: boolean, ids: string[] = []): ReactionSummary => ({ emoji, count, me, user_ids: ids });
const upd = (over: Partial<ReactionUpdate>): ReactionUpdate => ({
	channel_id: 'c', message_id: 'm', emoji: '👍', user_id: 'u1', added: true, count: 1, ...over,
});

describe('applyReactionUpdate', () => {
	it('creates the chip, then counts up and marks me', () => {
		const first = applyReactionUpdate(undefined, upd({ user_id: 'bob' }), 'me');
		expect(first).toEqual([r('👍', 1, false, ['bob'])]);
		const second = applyReactionUpdate(first, upd({ user_id: 'me', count: 2 }), 'me');
		expect(second).toEqual([r('👍', 2, true, ['bob', 'me'])]);
	});

	it('keeps the order emoji were first used in and takes the count from the server', () => {
		let list = applyReactionUpdate(undefined, upd({ emoji: '❤️', user_id: 'a' }), 'me');
		list = applyReactionUpdate(list, upd({ emoji: '👍', user_id: 'a' }), 'me');
		list = applyReactionUpdate(list, upd({ emoji: '❤️', user_id: 'b', count: 40 }), 'me');
		expect(list?.map((x) => x.emoji)).toEqual(['❤️', '👍']);
		expect(list?.[0].count).toBe(40);
	});

	it('removes the user, clears me and drops an emoji nobody uses', () => {
		const start = [r('👍', 2, true, ['a', 'me'])];
		const less = applyReactionUpdate(start, upd({ user_id: 'me', added: false, count: 1 }), 'me');
		expect(less).toEqual([r('👍', 1, false, ['a'])]);
		const gone = applyReactionUpdate(less, upd({ user_id: 'a', added: false, count: 0 }), 'me');
		expect(gone).toBeUndefined();
	});

	it('does not mark me for someone else, nor unmark me when someone else leaves', () => {
		const start = [r('👍', 2, true, ['me', 'a'])];
		expect(applyReactionUpdate(start, upd({ user_id: 'a', added: false, count: 1 }), 'me')?.[0].me).toBe(true);
	});

	it('shows at most the first ten reactors but keeps the full count', () => {
		let list: ReactionSummary[] | undefined;
		for (let i = 1; i <= 12; i++) list = applyReactionUpdate(list, upd({ user_id: `u${i}`, count: i }), 'me');
		expect(list?.[0].user_ids).toHaveLength(10);
		expect(list?.[0].count).toBe(12);
	});

	it('ignores a removal for an emoji it never had', () => {
		const list = [r('👍', 1, false, ['a'])];
		expect(applyReactionUpdate(list, upd({ emoji: '🔥', added: false, count: 0 }), 'me')).toBe(list);
	});
});

describe('reactionToggle and reactionBlock', () => {
	it('removes only when I already reacted with that emoji', () => {
		const list = [r('👍', 2, true), r('❤️', 1, false)];
		expect(reactionToggle(list, '👍')).toBe('remove');
		expect(reactionToggle(list, '❤️')).toBe('add');
		expect(reactionToggle(undefined, '👍')).toBe('add');
	});

	it('a second emoji of mine is never blocked: it replaces the first', () => {
		const list = [r('a', 1, true), r('d', 5, false)];
		expect(reactionBlock(list, 'd')).toBeNull();
		expect(myReaction(list)).toBe('a');
		expect(myReaction([r('d', 5, false)])).toBeUndefined();
	});

	it('replacing my sole reaction frees a slot on a full message', () => {
		const list = [r('mine', 1, true), ...Array.from({ length: MAX_REACTIONS_PER_MESSAGE - 1 }, (_, i) => r(`e${i}`, 1, false))];
		expect(reactionBlock(list, 'new')).toBeNull();
		const shared = [r('mine', 2, true), ...list.slice(1)];
		expect(reactionBlock(shared, 'new')).toBe('reaction_limit');
	});

	it('applies the replace as the removal of the old emoji then the addition of the new one', () => {
		let list: ReactionSummary[] | undefined = [r('👍', 1, true, ['me']), r('🔥', 1, false, ['a'])];
		list = applyReactionUpdate(list, upd({ emoji: '👍', user_id: 'me', added: false, count: 0 }), 'me');
		list = applyReactionUpdate(list, upd({ emoji: '🔥', user_id: 'me', added: true, count: 2 }), 'me');
		expect(list?.map((x) => [x.emoji, x.count, x.me])).toEqual([['🔥', 2, true]]);
	});

	it('refuses a 21st distinct emoji', () => {
		const list = Array.from({ length: MAX_REACTIONS_PER_MESSAGE }, (_, i) => r(`e${i}`, 1, false));
		expect(reactionBlock(list, 'new')).toBe('reaction_limit');
		expect(reactionBlock(list, 'e0')).toBeNull();
	});

	it('offers six quick emoji', () => {
		expect(QUICK_REACTIONS).toHaveLength(6);
	});
});

describe('applyReactionToPages', () => {
	const msg = (id: string): Message => ({ id, channel_id: 'c' } as Message);

	it('updates only the matching message, and returns the same object when it is not cached', () => {
		const data = { pages: [[msg('m'), msg('n')], [msg('o')]] };
		const out = applyReactionToPages(data, upd({}), 'me');
		expect(out?.pages[0][0].reactions).toEqual([r('👍', 1, false, ['u1'])]);
		expect(out?.pages[0][1].reactions).toBeUndefined();
		expect(applyReactionToPages(data, upd({ message_id: 'zzz' }), 'me')).toBe(data);
		expect(applyReactionToPages(undefined, upd({}), 'me')).toBeUndefined();
	});
});

describe('reactorNames', () => {
	it('resolves known ids and counts the rest as more', () => {
		const out = reactorNames(r('👍', 14, false, ['a', 'b', 'ghost']), { a: 'Ann', b: 'Bob' });
		expect(out).toEqual({ names: ['Ann', 'Bob'], more: 12 });
	});
});
