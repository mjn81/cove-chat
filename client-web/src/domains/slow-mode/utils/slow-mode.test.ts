import { describe, expect, it } from 'vitest';

import {
	deadlineAfterLoad,
	deadlineAfterOwnMessage,
	deadlineAfterRefusal,
	formatCountdown,
	secondsLeft,
	slowModeApplies,
	slowModeOn,
} from './slow-mode';

describe('slow mode helpers', () => {
	it('formats countdowns', () => {
		expect(formatCountdown(0)).toBe('0:00');
		expect(formatCountdown(12)).toBe('0:12');
		expect(formatCountdown(11.2)).toBe('0:12');
		expect(formatCountdown(65)).toBe('1:05');
		expect(formatCountdown(3600)).toBe('1:00:00');
	});

	it('applies only to plain members of a channel in slow mode', () => {
		expect(slowModeOn({ slow_mode_seconds: 30 })).toBe(true);
		expect(slowModeOn({ slow_mode_seconds: 0 })).toBe(false);
		expect(slowModeApplies({ slow_mode_seconds: 30, user_role: 0 })).toBe(true);
		expect(slowModeApplies({ slow_mode_seconds: 30, user_role: 10 })).toBe(false);
		expect(slowModeApplies({ slow_mode_seconds: 30, user_role: 20 })).toBe(false);
		expect(slowModeApplies({ slow_mode_seconds: 0, user_role: 0 })).toBe(false);
	});

	it('works out deadlines', () => {
		expect(secondsLeft(undefined, 100)).toBe(0);
		expect(secondsLeft(100, 100)).toBe(0);
		expect(secondsLeft(1500, 0)).toBe(2);
		expect(deadlineAfterRefusal(1000, 5000)).toBe(6000);
		expect(deadlineAfterRefusal(1000, undefined)).toBe(2000);
		expect(deadlineAfterOwnMessage(1000, { slow_mode_seconds: 10, user_role: 0 })).toBe(11000);
		expect(deadlineAfterOwnMessage(1000, { slow_mode_seconds: 10, user_role: 20 })).toBeUndefined();
		expect(deadlineAfterLoad(undefined, 1000, 4000)).toBe(5000);
		expect(deadlineAfterLoad(9000, 1000, 4000)).toBe(9000);
		expect(deadlineAfterLoad(3, 1000, undefined)).toBe(3);
	});
});
