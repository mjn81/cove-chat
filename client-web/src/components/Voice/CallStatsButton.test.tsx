import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { UdpCallStats } from '@/rtc/udp-bridge';

const state = vi.hoisted(() => ({ udp: true, stats: null as unknown }));
vi.mock('@/rtc/call-manager', () => ({
	isUdpCall: () => state.udp,
	udpCallStats: vi.fn(async () => state.stats),
}));
vi.mock('@cove-suite/ui', async (importOriginal) => {
	const actual = await importOriginal<typeof import('@cove-suite/ui')>();
	const React = await import('react');
	const Ctx = React.createContext<{ open: boolean; set: (o: boolean) => void }>({ open: false, set: () => {} });
	return {
		...actual,
		Popover: ({ open, onOpenChange, children }: { open: boolean; onOpenChange: (o: boolean) => void; children: React.ReactNode }) => (
			<Ctx.Provider value={{ open, set: onOpenChange }}>{children}</Ctx.Provider>
		),
		PopoverTrigger: ({ children }: { children: React.ReactElement<{ onClick?: () => void }> }) => {
			const c = React.useContext(Ctx);
			return React.cloneElement(children, { onClick: () => c.set(!c.open) });
		},
		PopoverContent: ({ children }: { children: React.ReactNode }) => (React.useContext(Ctx).open ? <div>{children}</div> : null),
	};
});
vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (key: string, vars?: Record<string, string>) => (vars?.value !== undefined ? `${key}:${vars.value}` : key),
	}),
}));

import { CallStatsButton, StatsTable } from './CallStatsButton';
import { udpCallStats } from '@/rtc/call-manager';

const sample: UdpCallStats = {
	cipher: 'AES-256-GCM',
	epoch: 2,
	ratchets: 2,
	packetsSent: 1200,
	packetsReceived: 950,
	packetsLost: 50,
	nacksSent: 7,
	packetsRecovered: 6,
	bytesSent: 100000,
	bytesReceived: 90000,
	bytesPerSecUp: 2048,
	bytesPerSecDown: 4096,
	rttMillis: 12.4,
	droppedFrames: 0,
};

describe('StatsTable', () => {
	it('shows every counter', () => {
		render(<StatsTable stats={sample} />);
		for (const v of ['AES-256-GCM', '1200', '950', '50 (5.0%)', '7', 'call.stats.rate:2.0', 'call.stats.rate:4.0', 'call.stats.ms:12']) {
			expect(screen.getByText(v)).toBeTruthy();
		}
	});

	it('waits for data, and shows a dash before the round trip is measured', () => {
		const { rerender } = render(<StatsTable stats={null} />);
		expect(screen.getByText('call.stats.waiting')).toBeTruthy();
		rerender(<StatsTable stats={{ ...sample, rttMillis: 0 }} />);
		expect(screen.getByText('–')).toBeTruthy();
	});
});

describe('CallStatsButton', () => {
	beforeEach(() => {
		state.udp = true;
		state.stats = sample;
		vi.mocked(udpCallStats).mockClear();
	});

	it('renders nothing outside a UDP call', () => {
		state.udp = false;
		const { container } = render(<CallStatsButton className="x" />);
		expect(container.innerHTML).toBe('');
	});

	it('opens on click and refreshes every second while open', async () => {
		render(<CallStatsButton className="x" />);
		expect(udpCallStats).not.toHaveBeenCalled();
		fireEvent.click(screen.getByRole('button', { name: 'call.stats.title' }));
		expect(await screen.findByText('AES-256-GCM')).toBeTruthy();
		const first = vi.mocked(udpCallStats).mock.calls.length;
		expect(first).toBeGreaterThanOrEqual(1);
		await waitFor(() => expect(vi.mocked(udpCallStats).mock.calls.length).toBeGreaterThan(first), { timeout: 3000 });
	});
});
