import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
	DRAFT_PREVIEW_MAX,
	DRAFT_SYNC_DELAY_MS,
	DraftSyncer,
	draftPreview,
	rowDraftPreview,
	shouldDropForRemoteDelete,
	shouldTakeRemoteDraft,
} from './drafts';

describe('DraftSyncer (debounce)', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it('waits for typing to pause and sends once, not per keystroke', async () => {
		const push = vi.fn().mockResolvedValue(undefined);
		const s = new DraftSyncer(push);
		for (let i = 0; i < 10; i++) {
			s.touch('a');
			await vi.advanceTimersByTimeAsync(300); // typing faster than the delay
		}
		expect(push).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		expect(push).toHaveBeenCalledTimes(1);
		expect(push).toHaveBeenCalledWith('a');
	});

	it('uses about 1.5 s of idle time', () => {
		expect(DRAFT_SYNC_DELAY_MS).toBe(1500);
	});

	it('keeps chats apart and flushes one chat immediately (blur, chat switch)', async () => {
		const push = vi.fn().mockResolvedValue(undefined);
		const s = new DraftSyncer(push);
		s.touch('a');
		s.touch('b');
		await s.flush('a');
		expect(push.mock.calls).toEqual([['a']]);
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		expect(push.mock.calls).toEqual([['a'], ['b']]);
	});

	it('flush does nothing when nothing is waiting, force always sends', async () => {
		const push = vi.fn().mockResolvedValue(undefined);
		const s = new DraftSyncer(push);
		await s.flush('a');
		expect(push).not.toHaveBeenCalled();
		await s.force('a');
		expect(push).toHaveBeenCalledTimes(1);
	});

	it('is dirty from the first edit until the request finished', async () => {
		let release!: () => void;
		const push = vi.fn(() => new Promise<void>((r) => (release = r)));
		const s = new DraftSyncer(push);
		expect(s.isDirty('a')).toBe(false);
		s.touch('a');
		expect(s.isDirty('a')).toBe(true);
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		expect(s.isDirty('a')).toBe(true); // request in flight
		release();
		await vi.advanceTimersByTimeAsync(0);
		expect(s.isDirty('a')).toBe(false);
	});

	it('never overlaps two requests of one chat', async () => {
		const order: string[] = [];
		let release!: () => void;
		const push = vi.fn(async () => {
			order.push('start');
			await new Promise<void>((r) => (release = r));
			order.push('end');
		});
		const s = new DraftSyncer(push);
		s.touch('a');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		const second = s.force('a'); // a deletion queued behind the save on its way
		await vi.advanceTimersByTimeAsync(0);
		expect(push).toHaveBeenCalledTimes(1);
		release();
		await vi.advanceTimersByTimeAsync(0);
		release();
		await second;
		expect(order).toEqual(['start', 'end', 'start', 'end']);
	});

	it('survives a failing request and sends the next edit', async () => {
		const push = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(undefined);
		const s = new DraftSyncer(push);
		await s.force('a');
		await s.force('a');
		expect(push).toHaveBeenCalledTimes(2);
		expect(s.isDirty('a')).toBe(false);
	});

	it('reset drops what is waiting', async () => {
		const push = vi.fn().mockResolvedValue(undefined);
		const s = new DraftSyncer(push);
		s.touch('a');
		s.reset();
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS * 2);
		expect(push).not.toHaveBeenCalled();
	});
});

describe('taking a draft from another device', () => {
	const idle = { focused: false, dirty: false, localUpdatedAt: 0 };

	it('takes a newer draft when the composer is idle', () => {
		expect(shouldTakeRemoteDraft(idle, 100)).toBe(true);
		expect(shouldTakeRemoteDraft({ ...idle, localUpdatedAt: 50 }, 100)).toBe(true);
	});

	it('never overwrites a focused composer', () => {
		expect(shouldTakeRemoteDraft({ ...idle, focused: true }, 1e12)).toBe(false);
		expect(shouldDropForRemoteDelete({ focused: true, dirty: false })).toBe(false);
	});

	it('never overwrites text with a change still waiting to be sent', () => {
		expect(shouldTakeRemoteDraft({ ...idle, dirty: true }, 1e12)).toBe(false);
		expect(shouldDropForRemoteDelete({ focused: false, dirty: true })).toBe(false);
	});

	it('keeps newer or equal local text', () => {
		expect(shouldTakeRemoteDraft({ ...idle, localUpdatedAt: 100 }, 100)).toBe(false);
		expect(shouldTakeRemoteDraft({ ...idle, localUpdatedAt: 200 }, 100)).toBe(false);
	});

	it('empties the local draft on another device’s deletion only when idle', () => {
		expect(shouldDropForRemoteDelete({ focused: false, dirty: false })).toBe(true);
	});
});

describe('draft preview in the chat list', () => {
	it('flattens line breaks and spaces', () => {
		expect(draftPreview('  hello\n\n  world   again ')).toBe('hello world again');
	});

	it('cuts long drafts with an ellipsis, by characters not code units', () => {
		const long = '😀'.repeat(DRAFT_PREVIEW_MAX + 20);
		const out = draftPreview(long);
		expect([...out].length).toBe(DRAFT_PREVIEW_MAX + 1);
		expect(out.endsWith('…')).toBe(true);
		expect(draftPreview('x'.repeat(DRAFT_PREVIEW_MAX))).toBe('x'.repeat(DRAFT_PREVIEW_MAX));
	});

	it('is empty for no text or only blanks', () => {
		expect(draftPreview(undefined)).toBe('');
		expect(draftPreview(' \n\t ')).toBe('');
	});

	it('replaces the last message in a closed chat', () => {
		expect(rowDraftPreview('see you at 6', { isActive: false, hasVoice: false, someoneTyping: false })).toBe('see you at 6');
	});

	it('is not shown for the open chat, during a call, or while someone types', () => {
		expect(rowDraftPreview('x', { isActive: true, hasVoice: false, someoneTyping: false })).toBe('');
		expect(rowDraftPreview('x', { isActive: false, hasVoice: true, someoneTyping: false })).toBe('');
		expect(rowDraftPreview('x', { isActive: false, hasVoice: false, someoneTyping: true })).toBe('');
	});

	it('shows nothing without a draft', () => {
		expect(rowDraftPreview(undefined, { isActive: false, hasVoice: false, someoneTyping: false })).toBe('');
	});
});
