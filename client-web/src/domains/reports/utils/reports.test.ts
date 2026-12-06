import { describe, expect, it } from 'vitest';

import type { Channel, Message } from '@/types/api';
import { availableActions, buildEvidence, canReportMessage, canReportUser, reportErrorKey, type ReportItem } from './reports';

type M = Message & { text?: string };
const msg = (id: string, n: number, text: string | undefined, extra: Partial<M> = {}): M =>
	({ id, channel_id: 'c', sender_id: 'u2', type: 'text', sent_at: `2026-01-01T00:00:${String(n).padStart(2, '0')}Z`, text, ...extra }) as M;

describe('buildEvidence', () => {
	const feed = Array.from({ length: 9 }, (_, i) => msg(`m${i}`, i, `text ${i}`));

	it('shares the reported text with the nearest messages, oldest first, at most five', () => {
		const ev = buildEvidence(feed, 'm4');
		expect(ev?.message?.text).toBe('text 4');
		expect(ev?.context?.map((c) => c.text)).toEqual(['text 2', 'text 3', 'text 5', 'text 6', 'text 7']);
	});

	it('caps the context at five lines', () => {
		const ev = buildEvidence(feed, 'm4');
		expect((ev?.context ?? []).length).toBeLessThanOrEqual(5);
	});

	it('skips unreadable messages and shares nothing for an unreadable reported one', () => {
		const mixed = [msg('a', 1, 'one'), msg('b', 2, undefined), msg('c', 3, 'three', { type: 'image' } as unknown as Partial<M>)];
		expect(buildEvidence(mixed, 'a')?.context).toBeUndefined();
		expect(buildEvidence(mixed, 'b')).toBeUndefined();
		expect(buildEvidence(mixed, 'c')).toBeUndefined();
		expect(buildEvidence(mixed, 'missing')).toBeUndefined();
	});

	it('limits very long text', () => {
		const ev = buildEvidence([msg('a', 1, 'x'.repeat(9000))], 'a');
		expect(ev?.message?.text.length).toBe(4000);
	});
});

describe('who can be reported', () => {
	const channel = { id: 'c', member_system: { sys: true } } as unknown as Channel;
	it('not yourself, the Cove account, unsent messages, or when signed out', () => {
		expect(canReportMessage(msg('a', 1, 'x'), 'me', channel)).toBe(true);
		expect(canReportMessage(msg('a', 1, 'x', { sender_id: 'me' }), 'me', channel)).toBe(false);
		expect(canReportMessage(msg('a', 1, 'x', { sender_id: 'sys' }), 'me', channel)).toBe(false);
		expect(canReportMessage(msg('a', 1, 'x', { pending: true } as unknown as Partial<M>), 'me', channel)).toBe(false);
		expect(canReportMessage(msg('a', 1, 'x'), undefined, channel)).toBe(false);
		expect(canReportUser('u2', 'me', false)).toBe(true);
		expect(canReportUser('me', 'me', false)).toBe(false);
		expect(canReportUser('sys', 'me', true)).toBe(false);
	});
});

describe('reportErrorKey and actions', () => {
	it('maps API codes to messages', () => {
		expect(reportErrorKey('report_duplicate')).toBe('apiErrors.report_duplicate');
		expect(reportErrorKey('report_rate_limited')).toBe('apiErrors.report_rate_limited');
		expect(reportErrorKey('report_closed')).toBe('apiErrors.report_closed');
		expect(reportErrorKey(undefined)).toBe('apiErrors.report_failed');
	});

	const base = { id: 'r', kind: 'message', channel_id: 'c', message_id: 'm', status: 'open' } as ReportItem;
	it('offers delete and jump only for message reports, kick only when allowed', () => {
		expect(availableActions(base, true)).toEqual({ deleteMessage: true, warn: true, kick: true, jump: true });
		expect(availableActions(base, false).kick).toBe(false);
		const user = { ...base, kind: 'user', message_id: undefined } as ReportItem;
		expect(availableActions(user, true)).toMatchObject({ deleteMessage: false, jump: false });
	});
});
