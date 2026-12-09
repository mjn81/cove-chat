import { beforeAll, describe, expect, it } from 'vitest';
import i18n, { loadLanguage } from '@/i18n';
import {
	TYPING_EXPIRY_MS,
	TYPING_SEND_INTERVAL_MS,
	activeTypers,
	clearTyping,
	createTypingThrottle,
	isTypingDraft,
	noteTyping,
	pruneTyping,
	typingText,
} from './typing';

// Only English is bundled; the tests below read the other languages directly.
beforeAll(async () => {
	await Promise.all(['fa', 'ar', 'ru', 'tr'].map(loadLanguage));
});

describe('typing throttle', () => {
	it('sends at most once per interval per channel', () => {
		let now = 1000;
		const th = createTypingThrottle(() => now);
		expect(th.shouldSend('c1')).toBe(true);
		now += TYPING_SEND_INTERVAL_MS - 1;
		expect(th.shouldSend('c1')).toBe(false);
		expect(th.shouldSend('c2')).toBe(true);
		now += 1;
		expect(th.shouldSend('c1')).toBe(true);
	});

	it('stops only after a typing was sent, and then allows an immediate typing', () => {
		const th = createTypingThrottle(() => 5);
		expect(th.stop('c1')).toBe(false);
		th.shouldSend('c1');
		expect(th.active()).toEqual(['c1']);
		expect(th.stop('c1')).toBe(true);
		expect(th.stop('c1')).toBe(false);
		expect(th.shouldSend('c1')).toBe(true);
	});

	it('does not announce empty drafts or slash commands', () => {
		expect(isTypingDraft('')).toBe(false);
		expect(isTypingDraft('   ')).toBe(false);
		expect(isTypingDraft('/help')).toBe(false);
		expect(isTypingDraft('hello')).toBe(true);
	});
});

describe('typing state', () => {
	it('expires an entry 6 s after the last event', () => {
		let s = noteTyping({}, 'c1', 'alice', 0);
		expect(activeTypers(s, 'c1', TYPING_EXPIRY_MS - 1)).toEqual(['alice']);
		expect(activeTypers(s, 'c1', TYPING_EXPIRY_MS)).toEqual([]);
		s = noteTyping(s, 'c1', 'alice', 4000);
		expect(activeTypers(s, 'c1', 4000 + TYPING_EXPIRY_MS - 1)).toEqual(['alice']);
		expect(pruneTyping(s, 4000 + TYPING_EXPIRY_MS)).toEqual({});
	});

	it('prune keeps live entries and returns the same object when nothing expired', () => {
		const s = noteTyping(noteTyping({}, 'c1', 'alice', 0), 'c1', 'bob', 5000);
		expect(pruneTyping(s, 6000)).toEqual({ c1: { bob: 5000 } });
		expect(pruneTyping(s, 100)).toBe(s);
	});

	it('clears one person (stop or message) and nobody else', () => {
		let s = noteTyping(noteTyping({}, 'c1', 'alice', 0), 'c1', 'bob', 1);
		s = clearTyping(s, 'c1', 'alice');
		expect(activeTypers(s, 'c1', 10)).toEqual(['bob']);
		expect(clearTyping(s, 'c1', 'nobody')).toBe(s);
		expect(clearTyping(s, 'c1', 'bob')).toEqual({});
	});

	it('lists typers oldest first and leaves out the signed-in user', () => {
		let s = noteTyping({}, 'c1', 'bob', 20);
		s = noteTyping(s, 'c1', 'me', 5);
		s = noteTyping(s, 'c1', 'alice', 10);
		expect(activeTypers(s, 'c1', 30, 'me')).toEqual(['alice', 'bob']);
	});
});

describe('typing text', () => {
	const en = i18n.getFixedT('en');
	it('names one or two people and counts three or more', () => {
		expect(typingText(en, ['Alice'], 1)).toBe('Alice is typing');
		expect(typingText(en, ['Alice', 'Bob'], 2)).toBe('Alice and Bob are typing');
		expect(typingText(en, ['Alice', 'Bob', 'Cy'], 3)).toBe('3 people are typing');
		expect(typingText(en, [], 0)).toBe('');
	});

	it('falls back to a count when a name is unknown', () => {
		expect(typingText(en, [], 1)).toBe('1 person is typing');
	});

	it('uses the right plural forms in Russian', () => {
		const ru = i18n.getFixedT('ru');
		expect(typingText(ru, [], 3)).toBe('3 человека печатают');
		expect(typingText(ru, [], 5)).toBe('5 человек печатают');
		expect(typingText(ru, [], 21)).toBe('21 человек печатает');
	});

	it('uses the right plural forms in Arabic', () => {
		const ar = i18n.getFixedT('ar');
		expect(typingText(ar, [], 3)).toBe('3 أشخاص يكتبون');
		expect(typingText(ar, [], 11)).toBe('11 شخصًا يكتبون');
		expect(typingText(ar, [], 100)).toBe('100 شخص يكتبون');
	});

	it('has Farsi and Turkish texts', () => {
		expect(typingText(i18n.getFixedT('tr'), ['Ali'], 1)).toBe('Ali yazıyor');
		expect(typingText(i18n.getFixedT('fa'), ['Ali', 'Sara'], 2)).toContain('Sara');
	});
});
