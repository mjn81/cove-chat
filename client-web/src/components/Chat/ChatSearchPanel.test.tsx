import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';

import '@/i18n';
import { NO_FILTERS, type SearchFilters } from '@/lib/history-filter';
import type { IndexedMessage } from '@/lib/history-index';
import type { Channel } from '@/types/api';

const history = vi.hoisted(() => ({
	view: { entries: [] as IndexedMessage[], scanning: false, complete: true, failed: false, scanMore: () => {} },
}));
vi.mock('@/hooks/useHistoryIndex', () => ({ useHistoryIndex: () => history.view }));

// jsdom lacks the pointer-capture and scroll APIs Radix Select calls while opening.
Element.prototype.hasPointerCapture ??= () => false;
Element.prototype.releasePointerCapture ??= () => {};
Element.prototype.scrollIntoView ??= () => {};

import { ChatSearchPanel } from './ChatSearchPanel';

const entry = (id: string, sender: string, sent_at: string, text: string, kinds: IndexedMessage['kinds'] = []): IndexedMessage => ({
	id,
	sender_id: sender,
	sent_at,
	type: 'text',
	text,
	links: [],
	kinds,
});

const channel = { id: 'c1', members: ['u1', 'u2'], member_names: { u1: 'Alice', u2: 'Bob' } } as unknown as Channel;

function Harness({ initial, onJump }: { initial: SearchFilters; onJump: (id: string) => void }) {
	const [filters, setFilters] = useState(initial);
	return <ChatSearchPanel channel={channel} filters={filters} onFiltersChange={setFilters} onJump={onJump} showFilters />;
}

describe('ChatSearchPanel', () => {
	history.view.entries = [
		entry('3', 'u2', '2026-03-10T12:00:00Z', 'budget photo', ['media']),
		entry('2', 'u1', '2026-03-09T12:00:00Z', 'budget sheet', ['file']),
		entry('1', 'u1', '2026-03-01T12:00:00Z', 'hello'),
	];

	it('shows a hint, not results, until something is set', () => {
		render(<Harness initial={NO_FILTERS} onJump={() => {}} />);
		expect(screen.getByText('Type a word or pick a filter to search this chat.')).toBeInTheDocument();
		expect(screen.queryAllByRole('listitem')).toHaveLength(0);
	});

	it('combines the text with sender and has filters and jumps to a result', async () => {
		const onJump = vi.fn();
		render(<Harness initial={{ ...NO_FILTERS, query: 'budget' }} onJump={onJump} />);
		expect(screen.getAllByRole('listitem')).toHaveLength(2);

		// The sender filter is the app's Select (a combobox), not a native <select>.
		const sender = screen.getByRole('combobox', { name: 'Sender' });
		expect(sender.tagName).toBe('BUTTON');
		fireEvent.keyDown(sender, { key: 'ArrowDown' });
		const option = await screen.findByRole('option', { name: 'Alice' });
		fireEvent.keyDown(option, { key: 'Enter' });
		await waitFor(() => expect(screen.getAllByRole('listitem')).toHaveLength(1));
		expect(screen.getAllByRole('listitem')).toHaveLength(1);
		expect(screen.getByText('budget sheet')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'Media' }));
		expect(screen.getByText('No messages match.')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
		fireEvent.click(screen.getByRole('button', { name: 'File' }));
		fireEvent.click(screen.getByText('budget sheet'));
		expect(onJump).toHaveBeenCalledWith('2');
	});

	it('filters by date range with the custom calendar', async () => {
		render(<Harness initial={{ ...NO_FILTERS, from: '2026-03-05', to: '2026-03-10' }} onJump={() => {}} />);
		expect(screen.getAllByRole('listitem')).toHaveLength(2);
		fireEvent.click(screen.getByRole('button', { name: 'To' }));
		// The range is bounded: days before "from" are disabled.
		expect(await screen.findByRole('gridcell', { name: /March 4, 2026/ })).toBeDisabled();
		fireEvent.click(screen.getByRole('gridcell', { name: /March 9, 2026/ }));
		await waitFor(() => expect(screen.getAllByRole('listitem')).toHaveLength(1));
	}, 30_000);
});
