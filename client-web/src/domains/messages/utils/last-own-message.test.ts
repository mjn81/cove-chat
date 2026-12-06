import { describe, expect, it } from 'vitest';
import type { Message } from '@/types/api';
import { findLastEditableMessage } from './last-own-message';

type M = Pick<Message, 'id' | 'sender_id' | 'type' | 'pending'>;
const m = (id: string, sender_id: string, type: Message['type'] = 'text', pending?: M['pending']): M => ({ id, sender_id, type, pending });

describe('findLastEditableMessage', () => {
	it('picks the newest own text message from a newest-first list', () => {
		const list = [m('new', 'bob'), m('b', 'me'), m('a', 'me')];
		expect(findLastEditableMessage(list, 'me')?.id).toBe('b');
	});

	it('skips non-text messages and unsent ones', () => {
		const list = [m('p', 'me', 'text', 'sending'), m('f', 'me', 'file'), m('t', 'me')];
		expect(findLastEditableMessage(list, 'me')?.id).toBe('t');
	});

	it('returns undefined without an own text message or user', () => {
		expect(findLastEditableMessage([m('x', 'bob')], 'me')).toBeUndefined();
		expect(findLastEditableMessage([m('x', 'me')], undefined)).toBeUndefined();
	});
});
