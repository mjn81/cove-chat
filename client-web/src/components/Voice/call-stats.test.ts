import { describe, expect, it } from 'vitest';
import { formatKBps, formatRtt, lossPercent } from './call-stats';

describe('call stats formatting', () => {
	it('formats byte rates as KB/s', () => {
		expect(formatKBps(0)).toBe('0.0');
		expect(formatKBps(-5)).toBe('0.0');
		expect(formatKBps(Number.NaN)).toBe('0.0');
		expect(formatKBps(1536)).toBe('1.5');
		expect(formatKBps(250 * 1024)).toBe('250.0');
	});

	it('formats the round trip, and says nothing before it was measured', () => {
		expect(formatRtt(0)).toBeNull();
		expect(formatRtt(0.2)).toBe('1');
		expect(formatRtt(12.4)).toBe('12');
	});

	it('computes the loss share', () => {
		expect(lossPercent({ packetsLost: 0, packetsReceived: 0 })).toBe('0.0');
		expect(lossPercent({ packetsLost: 5, packetsReceived: 95 })).toBe('5.0');
		expect(lossPercent({ packetsLost: 1, packetsReceived: 2 })).toBe('33.3');
	});
});
