import { describe, expect, it } from 'vitest';
import type { Channel } from '@/types/api';
import { composerRestriction } from './composer-restriction';

const base = { id: 'c1', name: 'Team', members: ['a', 'b', 'c'] } as unknown as Channel;
const system = { id: 'c2', name: '', members: ['a', 'system:cove'], member_system: { 'system:cove': true } } as unknown as Channel;

describe('composerRestriction', () => {
	it('lets people write in an ordinary chat', () => {
		expect(composerRestriction(base, false)).toBeNull();
	});
	it('explains the system conversation', () => {
		expect(composerRestriction(system, false)).toBe('system');
	});
	it('explains a blocked person', () => {
		expect(composerRestriction(base, true)).toBe('blocked');
	});
});
