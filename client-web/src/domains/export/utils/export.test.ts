import { unzipSync, strFromU8 } from 'fflate';
import { describe, expect, it, vi } from 'vitest';
import type { Channel, Message } from '@/types/api';
import type { ExportLabels, ExportOptions, ExportSourceMessage } from '../types/export.types';
import { escapeHtml } from './export-html';
import { dayBoundary, safeFileName } from './export-model';
import { ExportCancelledError, runChatExport, type ExportDeps } from './export-runner';
import type { ExportSink } from './export-sink';

const LABELS: ExportLabels = {
	title: 'Chat export',
	exportedAt: 'Exported',
	range: 'Range',
	messages: 'Messages',
	edited: 'edited',
	replyTo: 'Reply to',
	pinned: 'Pinned',
	poll: 'Poll',
	pollClosed: 'closed',
	pollVotes: 'Voters',
	system: 'system',
	sticker: 'Sticker',
	invite: 'Invite',
	attachmentOmitted: 'not included',
	undecryptable: 'cannot decrypt',
	reactions: 'Reactions',
	noMessages: 'No messages',
	fromStart: 'beginning',
	untilNow: 'now',
};

const channel = {
	id: 'c1',
	name: 'Team <b>room</b>',
	members: ['u1', 'u2', 'u3'],
	member_names: { u1: 'Alice', u2: '<img src=x onerror=alert(1)>', u3: 'Cove' },
	member_domains: { u1: 'localhost', u2: 'other.example' },
	member_remote: { u2: true },
	member_system: { u3: true },
	created_at: '2026-01-01T00:00:00Z',
} as unknown as Channel;

/** Local-time ISO so the date range tests do not depend on the machine's time zone. */
const at = (day: string, hh = 12, mm = 0) => new Date(`${day}T${String(hh).padStart(2, '0')}:${String(mm).padStart(2, '0')}:00`).toISOString();

function msg(id: string, sentAt: string, extra: Partial<ExportSourceMessage> = {}): ExportSourceMessage {
	return {
		id,
		channel_id: 'c1',
		sender_id: 'u1',
		type: 'text',
		ciphertext: '',
		nonce: '',
		compression: '',
		sent_at: sentAt,
		text: `text of ${id}`,
		...extra,
	} as Message & { text?: string };
}

/** Memory sink that records chunks and what happened to the output. */
function memorySink() {
	const chunks: Uint8Array[] = [];
	const state = { closed: false, aborted: false };
	const sink: ExportSink = {
		write: (c) => void chunks.push(c),
		drain: async () => {},
		close: async () => {
			state.closed = true;
			return null;
		},
		abort: async () => {
			state.aborted = true;
		},
	};
	const bytes = () => {
		const out = new Uint8Array(chunks.reduce((n, c) => n + c.byteLength, 0));
		let at = 0;
		for (const c of chunks) {
			out.set(c, at);
			at += c.byteLength;
		}
		return out;
	};
	return { sink, state, bytes, text: () => strFromU8(bytes()) };
}

/** Pages `all` (newest first) `size` at a time, like the history endpoint. */
function pagedDeps(all: ExportSourceMessage[], size: number, extra: Partial<ExportDeps> = {}) {
	const calls: (string | undefined)[] = [];
	const deps: ExportDeps = {
		channel,
		chatName: 'Team <b>room</b>',
		exportedBy: 'Alice',
		labels: LABELS,
		dir: 'ltr',
		lang: 'en',
		now: () => new Date('2026-12-06T10:00:00Z'),
		formatLocal: (iso) => `local ${iso}`,
		yieldToMain: async () => {},
		sleep: async () => {},
		fetchPins: async () => [],
		fetchAttachment: async () => new Uint8Array([1, 2, 3]),
		async fetchPage(cursor) {
			calls.push(cursor);
			const start = cursor ? Number(cursor) : 0;
			const items = all.slice(start, start + size);
			const next = start + size < all.length ? String(start + size) : undefined;
			return { items, next_cursor: next };
		},
		...extra,
	};
	return { deps, calls };
}

const HTML: ExportOptions = { format: 'html', includeAttachments: false };
const JSON_OPTS: ExportOptions = { format: 'json', includeAttachments: false };
const live = () => new AbortController().signal;

describe('escapeHtml', () => {
	it('escapes the five markup characters', () => {
		expect(escapeHtml(`<a href="x" onclick='y'>&</a>`)).toBe('&lt;a href=&quot;x&quot; onclick=&#39;y&#39;&gt;&amp;&lt;/a&gt;');
	});
});

describe('HTML export never turns user text into markup', () => {
	it('escapes message text, names, attachment names, polls, reactions and replies', async () => {
		const evil = '<script>alert("xss")</script><img src=x onerror=alert(1)>';
		const all = [
			msg('m3', at('2026-03-03'), { sender_id: 'u2', text: 'reply', reply_to_id: 'm1', reactions: [{ emoji: '<svg onload=1>', count: 2, me: false, user_ids: ['u2'] }] }),
			msg('m2', at('2026-03-02'), {
				type: 'poll',
				text: JSON.stringify({ q: `<script>q</script>`, o: ['<b>one</b>', 'two'] }),
				poll: { options: 2, multiple: false, anonymous: false },
				poll_state: { counts: [2, 1], total_voters: 3, closed: true, my_votes: [] },
			}),
			msg('m1', at('2026-03-01'), { text: evil }),
			msg('f1', at('2026-03-01', 13), {
				type: 'file',
				text: JSON.stringify({ file_id: 'x', name: `"><script>bad()</script>.png`, mime: 'image/png', size: 3, nonce: 'AAAA' }),
			}),
		];
		const out = memorySink();
		const { deps } = pagedDeps(all, 10);
		await runChatExport({ format: 'html', includeAttachments: true }, deps, out.sink, live());
		const html = strFromU8(unzipSync(out.bytes())['chat.html']);

		// Nothing the users wrote survives as an element or an event handler attribute.
		const doc = new DOMParser().parseFromString(html, 'text/html');
		expect(doc.querySelectorAll('script').length).toBe(0);
		expect(doc.querySelectorAll('[onerror],[onload],[onclick]').length).toBe(0);
		expect(doc.querySelector('svg')).toBeNull();
		expect(doc.querySelector('b')).toBeNull();
		expect(html).not.toContain('<script');
		expect(html).not.toContain('<img src=x');
		// ...and the text itself is all there, as text.
		const text = doc.body.textContent ?? '';
		expect(text).toContain(evil);
		expect(text).toContain('<b>one</b>');
		expect(text).toContain('<img src=x onerror=alert(1)>');
		expect(doc.title).toBe('Team <b>room</b>');
		// A strict CSP is a second line of defence.
		expect(doc.querySelector('meta[http-equiv="Content-Security-Policy"]')?.getAttribute('content')).toContain("default-src 'none'");
	});

	it('marks edits, replies, pins, polls, system messages and day headings; text is dir=auto', async () => {
		const all = [
			msg('m3', at('2026-03-03'), { sender_id: 'u3', text: 'welcome' }),
			msg('m2', at('2026-03-03', 9), { text: 'answer', reply_to_id: 'm1', edited_at: at('2026-03-03', 10) }),
			msg('m1', at('2026-03-01'), { text: 'مرحبا' }),
		];
		const out = memorySink();
		const { deps } = pagedDeps(all, 10, { dir: 'rtl', lang: 'ar', fetchPins: async () => [{ messageId: 'm1', pinnedBy: 'u1', pinnedAt: at('2026-03-04') }] });
		await runChatExport(HTML, deps, out.sink, live());
		const doc = new DOMParser().parseFromString(out.text(), 'text/html');
		expect(doc.documentElement.getAttribute('dir')).toBe('rtl');
		expect(doc.documentElement.getAttribute('lang')).toBe('ar');
		expect([...doc.querySelectorAll('.day')].map((d) => d.textContent)).toEqual(['2026-03-01', '2026-03-03']);
		const articles = [...doc.querySelectorAll('article')];
		expect(articles.map((a) => a.id)).toEqual(['m-m1', 'm-m2', 'm-m3']);
		expect(articles[0].textContent).toContain('Pinned');
		expect(articles[1].textContent).toContain('edited');
		expect(articles[1].querySelector('.reply')?.textContent).toContain('Reply to');
		expect(articles[1].querySelector('.reply')?.textContent).toContain('مرحبا');
		expect(articles[2].classList.contains('system')).toBe(true);
		expect(articles[0].querySelector('.body')?.getAttribute('dir')).toBe('auto');
		expect(articles[0].querySelector('time')?.getAttribute('datetime')).toBe(at('2026-03-01'));
	});
});

describe('JSON export', () => {
	it('has a stable shape, oldest message first, with ISO and local times', async () => {
		const all = [
			msg('m2', at('2026-03-02'), {
				sender_id: 'u2',
				reply_to_id: 'm1',
				edited_at: at('2026-03-02', 13),
				reactions: [{ emoji: '👍', count: 2, me: true, user_ids: ['u1', 'u2'] }],
			}),
			msg('p1', at('2026-03-01', 15), {
				type: 'poll',
				text: JSON.stringify({ q: 'Lunch?', o: ['Pizza', 'Soup'] }),
				poll: { options: 2, multiple: true, anonymous: false, closes_at: at('2026-03-05') },
				poll_state: { counts: [3, 1], total_voters: 3, closed: false, my_votes: [0] },
			}),
			msg('m1', at('2026-03-01')),
		];
		const out = memorySink();
		const { deps } = pagedDeps(all, 2, { fetchPins: async () => [{ messageId: 'm1', pinnedBy: 'u2', pinnedAt: at('2026-03-06') }] });
		const { stats } = await runChatExport(JSON_OPTS, deps, out.sink, live());
		const doc = JSON.parse(out.text());

		expect(doc.format).toBe('cove-chat-export');
		expect(doc.version).toBe(1);
		expect(doc.chat).toMatchObject({ id: 'c1', name: 'Team <b>room</b>', type: 'channel' });
		expect(doc.range).toEqual({ from: null, to: null });
		expect(doc.messages.map((m: { id: string }) => m.id)).toEqual(['m1', 'p1', 'm2']);
		expect(doc.stats).toEqual({ messages: 3, attachments: 0, omitted_attachments: 0 });
		expect(stats.messages).toBe(3);

		const [m1, p1, m2] = doc.messages;
		expect(m1).toMatchObject({ sent_at: at('2026-03-01'), sent_at_local: `local ${at('2026-03-01')}`, text: 'text of m1', edited: false, sender: { id: 'u1', name: 'Alice', username: 'Alice' } });
		expect(m1.pinned).toEqual({ at: at('2026-03-06'), by: '<img src=x onerror=alert(1)>' });
		expect(p1.poll).toEqual({
			question: 'Lunch?',
			options: [{ text: 'Pizza', votes: 3 }, { text: 'Soup', votes: 1 }],
			total_voters: 3,
			closed: false,
			multiple: true,
			anonymous: false,
			closes_at: at('2026-03-05'),
		});
		expect(m2.sender.username).toBe('<img src=x onerror=alert(1)>@other.example');
		expect(m2.edited).toBe(true);
		expect(m2.edited_at).toBe(at('2026-03-02', 13));
		expect(m2.reply_to).toEqual({ id: 'm1', sender: 'Alice', preview: 'text of m1' });
		expect(m2.reactions).toEqual([{ emoji: '👍', count: 2, by: ['Alice', '<img src=x onerror=alert(1)>'] }]);
	});

	it('is valid for an empty range', async () => {
		const out = memorySink();
		const { deps } = pagedDeps([], 10);
		await runChatExport(JSON_OPTS, deps, out.sink, live());
		expect(JSON.parse(out.text()).messages).toEqual([]);
	});
});

describe('Markdown export', () => {
	it('quotes user text so it cannot start markup of its own', async () => {
		const out = memorySink();
		const { deps } = pagedDeps([msg('m1', at('2026-03-01'), { text: '# heading\n[x](javascript:alert(1))' })], 10);
		await runChatExport({ format: 'markdown', includeAttachments: false }, deps, out.sink, live());
		const md = out.text();
		expect(md).toContain('> \\# heading');
		expect(md).toContain('> \\[x\\](javascript:alert(1))');
		expect(md).not.toMatch(/^\[x\]/m);
	});
});

describe('date range', () => {
	const days = ['2026-03-05', '2026-03-04', '2026-03-03', '2026-03-02', '2026-03-01'];
	const all = days.map((d) => msg(`m${d.slice(-1)}`, at(d)));

	it('keeps only the picked local days, whole days included', async () => {
		const out = memorySink();
		const { deps } = pagedDeps(all, 10);
		// The last message of the "to" day (23:59) and the first of the "from" day (00:00) are inside.
		all.push(msg('late', at('2026-03-04', 23, 59)), msg('early', at('2026-03-02', 0, 0)));
		all.sort((a, b) => b.sent_at.localeCompare(a.sent_at));
		await runChatExport({ format: 'json', includeAttachments: false, from: '2026-03-02', to: '2026-03-04' }, deps, out.sink, live());
		const ids = JSON.parse(out.text()).messages.map((m: { id: string }) => m.id);
		expect(ids).toEqual(['early', 'm2', 'm3', 'm4', 'late']);
		all.length = 5;
	});

	it('stops paging once a page reaches before the start of the range', async () => {
		const many = Array.from({ length: 50 }, (_, i) => msg(`n${i}`, new Date(new Date(`2026-03-30T12:00:00`).getTime() - i * 86_400_000).toISOString()));
		const out = memorySink();
		const { deps, calls } = pagedDeps(many, 5);
		// n0 = Mar 30, n5 = Mar 25: the range starts on Mar 27, so the second page already crosses it.
		await runChatExport({ format: 'json', includeAttachments: false, from: '2026-03-27' }, deps, out.sink, live());
		expect(calls).toHaveLength(1);
		expect(JSON.parse(out.text()).messages).toHaveLength(4);
	});

	it('dayBoundary reads local days and rejects junk', () => {
		expect(dayBoundary('2026-03-04', false)?.getHours()).toBe(0);
		expect(dayBoundary('2026-03-04', true)?.getHours()).toBe(23);
		expect(dayBoundary('', false)).toBeNull();
		expect(dayBoundary('04.03.2026', false)).toBeNull();
	});
});

describe('paging, retries and cancel', () => {
	it('pages through the whole history and de-duplicates messages repeated across pages', async () => {
		const all = Array.from({ length: 23 }, (_, i) => msg(`m${String(23 - i).padStart(2, '0')}`, new Date(Date.UTC(2026, 2, 1, 12, 23 - i)).toISOString()));
		const out = memorySink();
		const { deps, calls } = pagedDeps(all, 10);
		const progress: number[] = [];
		await runChatExport(JSON_OPTS, deps, out.sink, live(), (p) => progress.push(p.fraction));
		expect(calls).toEqual([undefined, '10', '20']);
		const ids = JSON.parse(out.text()).messages.map((m: { id: string }) => m.id);
		expect(ids).toHaveLength(23);
		expect(ids[0]).toBe('m01');
		expect(ids[22]).toBe('m23');
		expect(progress.at(-1)).toBe(1);
		expect([...progress].sort((a, b) => a - b)).toEqual(progress);
	});

	it('retries a rate-limited page and then succeeds', async () => {
		const out = memorySink();
		const { deps } = pagedDeps([msg('m1', at('2026-03-01'))], 10);
		const real = deps.fetchPage;
		let first = true;
		deps.fetchPage = async (c) => {
			if (first) {
				first = false;
				throw Object.assign(new Error('slow down'), { status: 429 });
			}
			return real(c);
		};
		const sleep = vi.fn(async () => {});
		deps.sleep = sleep;
		await runChatExport(JSON_OPTS, deps, out.sink, live());
		expect(sleep).toHaveBeenCalledTimes(1);
		expect(JSON.parse(out.text()).messages).toHaveLength(1);
	});

	it('does not retry other errors and discards the output', async () => {
		const out = memorySink();
		const { deps } = pagedDeps([], 10, { fetchPage: async () => { throw Object.assign(new Error('boom'), { status: 500 }); } });
		await expect(runChatExport(JSON_OPTS, deps, out.sink, live())).rejects.toThrow('boom');
		expect(out.state.aborted).toBe(true);
		expect(out.state.closed).toBe(false);
	});

	it('cancel between pages rejects with ExportCancelledError, aborts the sink and fetches no more', async () => {
		const all = Array.from({ length: 40 }, (_, i) => msg(`m${i}`, new Date(Date.UTC(2026, 2, 1, 12, 40 - i)).toISOString()));
		const controller = new AbortController();
		const out = memorySink();
		const { deps, calls } = pagedDeps(all, 10, { yieldToMain: async () => { if (calls.length === 2) controller.abort(); } });
		await expect(runChatExport(JSON_OPTS, deps, out.sink, controller.signal)).rejects.toBeInstanceOf(ExportCancelledError);
		expect(calls).toHaveLength(2);
		expect(out.state.aborted).toBe(true);
		expect(out.state.closed).toBe(false);
	});

	it('cancel during an attachment download stops before anything is written', async () => {
		const controller = new AbortController();
		const file = msg('f1', at('2026-03-01'), { type: 'file', text: JSON.stringify({ file_id: 'x', name: 'a.bin', mime: 'application/octet-stream', size: 3, nonce: 'AAAA' }) });
		const out = memorySink();
		const { deps } = pagedDeps([file], 10, { fetchAttachment: async () => { controller.abort(); return new Uint8Array(3); } });
		await expect(runChatExport({ format: 'json', includeAttachments: true }, deps, out.sink, controller.signal)).rejects.toBeInstanceOf(ExportCancelledError);
		expect(out.state.aborted).toBe(true);
	});
});

describe('ZIP with attachments', () => {
	const fileMsg = (id: string, name: string, day: string, mime = 'image/png', type: 'file' | 'voice' | 'video' = 'file') =>
		msg(id, at(day), { type, text: JSON.stringify({ file_id: `file-${id}`, name, mime, size: 3, nonce: 'AAAA' }) });

	it('puts the document and a files/ folder of decrypted attachments in one archive, linked relatively', async () => {
		const all = [
			fileMsg('v1', 'voice.ogg', '2026-03-03', 'audio/ogg', 'voice'),
			fileMsg('f2', 'report ../final.pdf', '2026-03-02', 'application/pdf'),
			fileMsg('f1', 'photo.png', '2026-03-01'),
		];
		const fetched: string[] = [];
		const out = memorySink();
		const { deps } = pagedDeps(all, 2, {
			fetchAttachment: async (meta) => {
				fetched.push(meta.fileId);
				return new Uint8Array([...meta.fileId].map((c) => c.charCodeAt(0)));
			},
		});
		const { stats } = await runChatExport({ format: 'html', includeAttachments: true }, deps, out.sink, live());
		expect(out.state.closed).toBe(true);
		expect(stats).toMatchObject({ messages: 3, attachments: 3, omittedAttachments: 0 });

		const files = unzipSync(out.bytes());
		const names = Object.keys(files).sort();
		expect(names).toContain('chat.html');
		expect(names).toContain('files/00002_report .._final.pdf');
		expect(names).toHaveLength(4);
		expect(names.filter((n) => n.startsWith('files/'))).toHaveLength(3);
		for (const n of names) expect(n.split('/').every((part) => part !== '..')).toBe(true);

		const html = strFromU8(files['chat.html']);
		const doc = new DOMParser().parseFromString(html, 'text/html');
		const hrefs = [...doc.querySelectorAll('a[href^="files/"]')].map((a) => decodeURIComponent(a.getAttribute('href') ?? ''));
		for (const h of hrefs) expect(files[h]).toBeDefined();
		expect(doc.querySelector('audio[src^="files/"]')).not.toBeNull();
		expect(doc.querySelector('img[src^="files/"]')).not.toBeNull();
		// Decrypted bytes arrive unchanged.
		const photo = names.find((n) => n.endsWith('photo.png'))!;
		expect(strFromU8(files[photo])).toBe('file-f1');
		expect(fetched).toHaveLength(3);
	});

	it('stays a plain document when attachments are off, naming them but not fetching them', async () => {
		const out = memorySink();
		const fetchAttachment = vi.fn(async () => new Uint8Array(1));
		const { deps } = pagedDeps([fileMsg('f1', 'photo.png', '2026-03-01')], 10, { fetchAttachment });
		await runChatExport(JSON_OPTS, deps, out.sink, live());
		expect(fetchAttachment).not.toHaveBeenCalled();
		const m = JSON.parse(out.text()).messages[0];
		expect(m.attachment).toMatchObject({ name: 'photo.png', mime: 'image/png', omitted: 'not_requested' });
		expect(m.attachment.path).toBeUndefined();
	});

	it('leaves out attachments beyond the size cap and says so', async () => {
		const all = [fileMsg('f3', 'c.bin', '2026-03-03', 'x/y'), fileMsg('f2', 'b.bin', '2026-03-02', 'x/y'), fileMsg('f1', 'a.bin', '2026-03-01', 'x/y')];
		const out = memorySink();
		const { deps } = pagedDeps(all, 10, { maxAttachmentBytes: 6 });
		const { stats } = await runChatExport({ format: 'json', includeAttachments: true }, deps, out.sink, live());
		// Newest first: f3 and f2 fit (3 + 3), f1 does not.
		expect(stats).toMatchObject({ attachments: 2, omittedAttachments: 1 });
		const files = unzipSync(out.bytes());
		expect(Object.keys(files).filter((n) => n.startsWith('files/'))).toHaveLength(2);
		const doc = JSON.parse(strFromU8(files['chat.json']));
		const byId = Object.fromEntries(doc.messages.map((m: { id: string; attachment: unknown }) => [m.id, m.attachment]));
		expect((byId.f1 as { omitted: string }).omitted).toBe('size_cap');
		expect((byId.f2 as { path: string }).path).toMatch(/^files\//);
	});

	it('records a failed download as omitted instead of failing the export', async () => {
		const out = memorySink();
		const { deps } = pagedDeps([fileMsg('f1', 'a.bin', '2026-03-01', 'x/y')], 10, { fetchAttachment: async () => { throw new Error('gone'); } });
		const { stats } = await runChatExport({ format: 'json', includeAttachments: true }, deps, out.sink, live());
		expect(stats.omittedAttachments).toBe(1);
		const doc = JSON.parse(strFromU8(unzipSync(out.bytes())['chat.json']));
		expect(doc.messages[0].attachment.omitted).toBe('failed');
	});
});

describe('safeFileName', () => {
	it('removes path parts and reserved characters', () => {
		expect(safeFileName('../../etc/passwd')).not.toMatch(/[/\\]|^\./);
		expect(safeFileName('a<b>:c.txt')).toBe('a_b__c.txt');
		expect(safeFileName('')).toBe('file');
		expect(safeFileName('x'.repeat(200) + '.png').length).toBeLessThanOrEqual(80);
	});
});
