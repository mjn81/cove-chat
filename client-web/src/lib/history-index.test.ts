import { describe, expect, it, vi } from 'vitest';
import { indexMessage, scanHistory, withEntry, withoutMessage, type HistoryIndexState, type ScanDeps } from './history-index';
import type { Message } from '@/types/api';

const message = (n: number, type: Message['type'] = 'text', body = `text ${n}`): Message & { body: string } => ({
	id: `m${n}`,
	channel_id: 'c1',
	sender_id: n % 2 ? 'alice' : 'bob',
	type,
	ciphertext: body, // the fake decryption reads the body back from here
	nonce: 'n',
	compression: 'none',
	sent_at: new Date(Date.UTC(2026, 0, 1, 0, n)).toISOString(),
	body,
});

/** A chat of `total` messages, served newest first in pages of `size`, with the cursor being the next offset. */
function chat(total: number, size: number, made: (n: number) => Message & { body: string } = (n) => message(n)) {
	const all = Array.from({ length: total }, (_, i) => made(total - i)); // m<total> is the newest
	const calls: Array<string | undefined> = [];
	const fetchPage: ScanDeps['fetchPage'] = async (cursor) => {
		calls.push(cursor);
		const from = cursor ? Number(cursor) : 0;
		const items = all.slice(from, from + size);
		return { items, next_cursor: from + size < all.length ? String(from + size) : undefined };
	};
	return { all, calls, fetchPage };
}

function deps(over: Partial<ScanDeps> & { stored?: HistoryIndexState | null }) {
	let stored: HistoryIndexState | null = over.stored ?? null;
	const save = vi.fn(async (s: HistoryIndexState) => {
		stored = JSON.parse(JSON.stringify(s)) as HistoryIndexState;
	});
	const d: ScanDeps = {
		fetchPage: async () => ({ items: [] }),
		decrypt: async (m) => (m as Message & { body: string }).body,
		load: async () => stored,
		save,
		...over,
	};
	return { d, save, get stored() { return stored; } };
}

describe('indexMessage', () => {
	const base = { id: 'x', sender_id: 'u', sent_at: '2026-01-01T00:00:00Z' };
	it('indexes text with its links', () => {
		const e = indexMessage({ ...base, type: 'text' }, 'look: https://a.com/x.')!;
		expect(e.links).toEqual(['https://a.com/x']);
		expect(e.kinds).toEqual(['link']);
		expect(e.text).toBe('look: https://a.com/x.');
	});
	it('classifies files by mime and finds links in the caption only', () => {
		const file = (b: object) => indexMessage({ ...base, type: 'file' }, JSON.stringify(b))!;
		expect(file({ name: 'a.png', mime: 'image/png' }).kinds).toEqual(['media']);
		expect(file({ name: 'a.png', mime: 'image/png', as_document: true }).kinds).toEqual(['file']);
		expect(file({ name: 'a.mp3', mime: 'audio/mpeg' }).kinds).toEqual(['voice']);
		const doc = file({ name: 'https://not-a-link.com.pdf', mime: 'application/pdf', caption: 'spec https://a.com' });
		expect(doc.kinds).toEqual(['file', 'link']);
		expect(doc.links).toEqual(['https://a.com']);
		expect(doc.text).toContain('spec');
		expect(indexMessage({ ...base, type: 'file' }, 'not json')!.kinds).toEqual(['file']);
	});
	it('indexes voice and video, skips cards', () => {
		expect(indexMessage({ ...base, type: 'voice' }, '')!.kinds).toEqual(['voice']);
		expect(indexMessage({ ...base, type: 'video' }, '')!.kinds).toEqual(['media']);
		expect(indexMessage({ ...base, type: 'sticker' }, '{}')).toBeNull();
		expect(indexMessage({ ...base, type: 'invite' }, '{}')).toBeNull();
	});
});

describe('scanHistory', () => {
	it('reads the whole chat page by page, newest first, and caches it', async () => {
		const c = chat(25, 10);
		const t = deps({ fetchPage: c.fetchPage });
		const s = await scanHistory(t.d);
		expect(s.entries).toHaveLength(25);
		expect(s.entries[0].id).toBe('m25');
		expect(s.entries[24].id).toBe('m1');
		expect(s.complete).toBe(true);
		expect(s.backCursor).toBeUndefined();
		expect(c.calls).toEqual([undefined, '10', '20']);
		expect(t.save).toHaveBeenCalledTimes(1);
	});

	it('a second scan only fetches the new messages', async () => {
		const c = chat(25, 10);
		const t = deps({ fetchPage: c.fetchPage });
		await scanHistory(t.d);
		const grown = chat(27, 10);
		const decrypt = vi.fn(t.d.decrypt);
		const s = await scanHistory({ ...t.d, fetchPage: grown.fetchPage, decrypt });
		expect(grown.calls).toEqual([undefined]); // the first page overlaps what is cached
		expect(decrypt).toHaveBeenCalledTimes(2); // m26 and m27 only
		expect(s.entries.map((e) => e.id).slice(0, 3)).toEqual(['m27', 'm26', 'm25']);
		expect(s.entries).toHaveLength(27);
		expect(s.complete).toBe(true);
	});

	it('stops at the page cap and a later scan continues further back', async () => {
		const c = chat(55, 10);
		const t = deps({ fetchPage: c.fetchPage, maxPages: 2 });
		const first = await scanHistory(t.d);
		expect(first.entries).toHaveLength(20);
		expect(first.complete).toBe(false);
		expect(first.backCursor).toBe('20');

		c.calls.length = 0;
		const second = await scanHistory(t.d);
		// Fresh newest page (overlap), then straight on from the stored cursor.
		expect(c.calls).toEqual([undefined, '20']);
		expect(second.entries).toHaveLength(30);
		expect(second.backCursor).toBe('30');

		let s = second;
		for (let i = 0; i < 5 && !s.complete; i++) s = await scanHistory(t.d);
		expect(s.complete).toBe(true);
		expect(s.entries).toHaveLength(55);
	});

	it('reports progress while scanning and shows the cached entries first', async () => {
		const c = chat(15, 10);
		const t = deps({ fetchPage: c.fetchPage });
		await scanHistory(t.d);
		const seen: number[] = [];
		await scanHistory({ ...t.d, fetchPage: c.fetchPage, onProgress: (s) => seen.push(s.entries.length) });
		expect(seen[0]).toBe(15);
	});

	it('does not save when a message could not be decrypted, so the next scan retries it', async () => {
		const c = chat(5, 10);
		const t = deps({ fetchPage: c.fetchPage, decrypt: async (m) => (m.id === 'm3' ? '[encrypted]' : (m as Message & { body: string }).body) });
		const s = await scanHistory(t.d);
		expect(s.entries.map((e) => e.id)).toEqual(['m5', 'm4', 'm2', 'm1']);
		expect(t.save).not.toHaveBeenCalled();
	});

	it('stops when cancelled and saves nothing', async () => {
		const c = chat(50, 10);
		let stop = false;
		const t = deps({ fetchPage: async (cur) => { const p = await c.fetchPage(cur); stop = true; return p; }, cancelled: () => stop });
		const s = await scanHistory(t.d);
		expect(s.entries).toHaveLength(10);
		expect(t.save).not.toHaveBeenCalled();
	});

	it('indexes links of text messages and the kind of media messages', async () => {
		const c = chat(3, 10, (n) =>
			n === 3 ? message(3, 'text', 'x https://a.com/p') : n === 2 ? message(2, 'voice', '') : message(1, 'sticker', '{}'),
		);
		const s = await scanHistory(deps({ fetchPage: c.fetchPage }).d);
		expect(s.entries.map((e) => [e.id, e.kinds])).toEqual([['m3', ['link']], ['m2', ['voice']]]);
	});

	it('applies a deletion and an edit to a stored state', () => {
		const state: HistoryIndexState = {
			v: 1,
			complete: true,
			entries: [indexMessage({ id: 'b', sender_id: 'u', sent_at: '2026-01-02T00:00:00Z', type: 'text' }, 'b')!, indexMessage({ id: 'a', sender_id: 'u', sent_at: '2026-01-01T00:00:00Z', type: 'text' }, 'a')!],
		};
		expect(withoutMessage(state, 'b').entries.map((e) => e.id)).toEqual(['a']);
		const edited = withEntry(state, indexMessage({ id: 'a', sender_id: 'u', sent_at: '2026-01-01T00:00:00Z', type: 'text' }, 'https://new.com')!);
		expect(edited.entries.map((e) => e.id)).toEqual(['b', 'a']);
		expect(edited.entries[1].links).toEqual(['https://new.com']);
	});
});
