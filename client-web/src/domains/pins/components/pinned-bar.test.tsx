import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';

const state = vi.hoisted(() => ({
	pins: [] as unknown[],
	allowed: false,
	setPin: vi.fn(),
}));

vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o && 'current' in o ? `${k} ${o.current}/${o.total}` : k),
	}),
}));
vi.mock('../hooks/use-pins', () => ({
	usePins: () => ({ data: state.pins }),
	usePinActions: () => ({ allowed: state.allowed, setPin: state.setPin }),
}));
vi.mock('@/domains/emoji/components/emoji', () => ({ EmojiText: ({ text }: { text: string }) => <>{text}</> }));
vi.mock('@/utils/datetime', () => ({ formatClockTime: () => '12:00' }));

import { PinnedBar } from './pinned-bar';
import type { Channel } from '@/types/api';

const channel = { id: 'c1', name: 'team', members: ['me', 'u2', 'u3'], member_names: { u2: 'Alice' } } as unknown as Channel;

const pin = (id: string, text: string) => ({
	message_id: id,
	pinned_by: 'me',
	pinned_at: '2026-01-01T00:00:00Z',
	message: { id, channel_id: 'c1', sender_id: 'u2', type: 'text', sent_at: '2026-01-01T00:00:00Z', text },
});

describe('PinnedBar', () => {
	beforeEach(() => {
		state.pins = [pin('m3', 'third'), pin('m2', 'second'), pin('m1', 'first')];
		state.allowed = false;
		state.setPin = vi.fn();
	});

	it('renders nothing without pins', () => {
		state.pins = [];
		const { container } = render(<PinnedBar channel={channel} onJump={vi.fn()} />);
		expect(container).toBeEmptyDOMElement();
	});

	it('shows the newest pin with its counter, jumps to it on tap and cycles to the next older one', () => {
		const onJump = vi.fn();
		render(<PinnedBar channel={channel} onJump={onJump} />);
		expect(screen.getByText('third')).toBeInTheDocument();
		expect(screen.getByText('chat.pins.counter 1/3')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'chat.pins.jump' }));
		expect(onJump).toHaveBeenLastCalledWith('m3');
		expect(screen.getByText('second')).toBeInTheDocument();
		expect(screen.getByText('chat.pins.counter 2/3')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'chat.pins.jump' }));
		expect(onJump).toHaveBeenLastCalledWith('m2');
		fireEvent.click(screen.getByRole('button', { name: 'chat.pins.jump' }));
		expect(onJump).toHaveBeenLastCalledWith('m1');
		// Past the oldest it wraps to the newest again.
		expect(screen.getByText('third')).toBeInTheDocument();
		expect(screen.getByText('chat.pins.counter 1/3')).toBeInTheDocument();
	});

	it('names a message without text by its kind', () => {
		state.pins = [{ ...pin('m1', ''), message: { ...pin('m1', '').message, type: 'voice' } }];
		render(<PinnedBar channel={channel} onJump={vi.fn()} />);
		expect(screen.getByText('chat.pins.kind.voice')).toBeInTheDocument();
	});

	it('offers unpin in the full list only to people who may pin', () => {
		const { unmount } = render(<PinnedBar channel={channel} onJump={vi.fn()} />);
		fireEvent.click(screen.getByRole('button', { name: 'chat.pins.all' }));
		expect(screen.getAllByText('second').length).toBeGreaterThan(0);
		expect(screen.queryByRole('button', { name: 'chat.pins.unpin' })).toBeNull();
		unmount();

		state.allowed = true;
		render(<PinnedBar channel={channel} onJump={vi.fn()} />);
		fireEvent.click(screen.getByRole('button', { name: 'chat.pins.all' }));
		const unpins = screen.getAllByRole('button', { name: 'chat.pins.unpin' });
		expect(unpins).toHaveLength(3);
		fireEvent.click(unpins[1]);
		expect(state.setPin).toHaveBeenCalledWith('m2', false);
	});

	it('jumps from the list and closes it', () => {
		const onJump = vi.fn();
		render(<PinnedBar channel={channel} onJump={onJump} />);
		fireEvent.click(screen.getByRole('button', { name: 'chat.pins.all' }));
		const dialog = screen.getByRole('dialog');
		fireEvent.click(Array.from(dialog.querySelectorAll('button')).find((b) => b.textContent?.includes('first'))!);
		expect(onJump).toHaveBeenCalledWith('m1');
		expect(screen.queryByRole('dialog')).toBeNull();
	});
});
