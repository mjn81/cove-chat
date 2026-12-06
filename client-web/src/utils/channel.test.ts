import { describe, expect, it, vi } from 'vitest';
import type { Channel } from '@/types/api';

vi.mock('i18next', () => ({ default: { t: (key: string) => key } }));

import { getChannelDisplayName, isDirectMessage, isSavedChannel } from './channel';

const saved = { id: 's1', name: '', kind: 'saved', members: ['me'] } as Channel;
const dm = { id: 'd1', name: '', members: ['me', 'u2'], member_names: { u2: 'bob' } } as unknown as Channel;
const group = { id: 'g1', name: 'general', members: ['me', 'u2', 'u3'] } as Channel;

describe('isSavedChannel', () => {
	it('is true only for kind saved', () => {
		expect(isSavedChannel(saved)).toBe(true);
		expect(isSavedChannel(dm)).toBe(false);
		expect(isSavedChannel(group)).toBe(false);
		expect(isSavedChannel({ ...group, kind: '' })).toBe(false);
		expect(isSavedChannel(undefined)).toBe(false);
	});

	it('is never a direct message, even with two members and no name', () => {
		expect(isDirectMessage({ ...saved, members: ['me', 'ghost'] })).toBe(false);
		expect(isDirectMessage(dm)).toBe(true);
	});
});

describe('getChannelDisplayName', () => {
	it('shows the localized title for Saved Messages', () => {
		expect(getChannelDisplayName(saved, 'me')).toBe('savedMessages.title');
	});

	it('keeps DM and group names', () => {
		expect(getChannelDisplayName(dm, 'me')).toBe('bob');
		expect(getChannelDisplayName(group, 'me')).toBe('general');
	});
});
