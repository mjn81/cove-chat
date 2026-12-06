import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import type { ChannelFileEntry } from '@/api/client';

const entry = (id: string, mime: string, type: ChannelFileEntry['message_type'], name: string): ChannelFileEntry => ({
	id,
	owner_id: 'u1',
	channel_id: 'c1',
	size: 2048,
	mime,
	uploaded_at: '2026-01-01T00:00:00Z',
	message_id: `m-${id}`,
	message_type: type,
	message_sent_at: '2026-01-01T00:00:00Z',
	message_ciphertext: name, // the mocked decryption reads the name back from here
	message_nonce: 'n',
	message_compression: 'none',
});

const pages = vi.hoisted(() => ({ calls: [] as Array<{ kind?: string; cursor?: string }>, empty: false }));

vi.mock('@/api/client', () => ({
	apiChannelFiles: vi.fn(async (_c: string, kind?: string, cursor?: string) => {
		pages.calls.push({ kind, cursor });
		if (pages.empty) return { items: [], next_cursor: undefined };
		if (cursor === 'p2') {
			return { items: [entry('4', 'application/pdf', 'file', 'Çağrı raporu.pdf')], next_cursor: undefined };
		}
		return {
			items: [
				entry('1', 'image/png', 'file', 'holiday.png'),
				entry('2', 'application/pdf', 'file', 'Budget.pdf'),
				entry('3', 'audio/webm', 'voice', 'voice-note'),
				entry('5', 'image/gif', 'file', 'dance.gif'),
			],
			next_cursor: 'p2',
		};
	}),
}));

vi.mock('@/ws', () => ({
	// Stands in for the real channel-key decryption: the body is a JSON file description.
	decryptMessage: vi.fn(async (m: { ciphertext: string }) =>
		JSON.stringify({ name: m.ciphertext, size: 2048 }),
	),
	getChannelKey: () => null,
	base64ToBytes: () => new Uint8Array(),
	bytesToBase64: () => '',
	onWS: () => () => {},
}));

const history = vi.hoisted(() => ({
	view: {
		entries: [] as unknown[],
		scanning: false,
		complete: true,
		failed: false,
		scanMore: () => {},
	},
	enabledCalls: [] as boolean[],
}));

vi.mock('@/hooks/useHistoryIndex', () => ({
	useHistoryIndex: (_c: string, enabled: boolean) => {
		history.enabledCalls.push(enabled);
		return history.view;
	},
}));

vi.mock('../FileBubble', () => ({ FileBubble: () => <div>bubble</div> }));

import { ChannelFilesTab } from './ChannelFilesTab';

function renderTab(props: { onJumpToMessage?: (id: string) => void } = {}) {
	const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={qc}>
			<ChannelFilesTab channelId="c1" memberNames={{ u1: 'Alice' }} {...props} />
		</QueryClientProvider>,
	);
}

describe('ChannelFilesTab', () => {
	beforeEach(() => {
		pages.calls.length = 0;
		pages.empty = false;
		history.enabledCalls.length = 0;
		history.view.entries = [];
	});

	it('lists decrypted names, splits media from documents and pages with Load more', async () => {
		renderTab();
		expect(await screen.findByText('Budget.pdf')).toBeInTheDocument();
		expect(screen.getByText('voice-note')).toBeInTheDocument();
		expect(screen.getByTitle('holiday.png')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: /common.load_more/ }));
		expect(await screen.findByText('Çağrı raporu.pdf')).toBeInTheDocument();
		expect(pages.calls.at(-1)).toEqual({ kind: undefined, cursor: 'p2' });
	});

	it('asks the server for one kind per chip', async () => {
		renderTab();
		await screen.findByText('Budget.pdf');
		fireEvent.click(screen.getByRole('tab', { name: /filter_documents/ }));
		await waitFor(() => expect(pages.calls.at(-1)?.kind).toBe('document'));
		fireEvent.click(screen.getByRole('tab', { name: /filter_media/ }));
		await waitFor(() => expect(pages.calls.at(-1)?.kind).toBe('media'));
	});

	it('counts GIFs as GIFs: badge in the grid, own chip, and not among ordinary media', async () => {
		renderTab();
		await screen.findByText('Budget.pdf');
		const tile = screen.getByTitle('dance.gif');
		expect(tile).toHaveTextContent('gifs.badge');
		expect(screen.getByTitle('holiday.png')).not.toHaveTextContent('gifs.badge');

		fireEvent.click(screen.getByRole('tab', { name: /filter_gifs/ }));
		await waitFor(() => expect(pages.calls.at(-1)?.kind).toBe('media'));
		await waitFor(() => expect(screen.queryByTitle('holiday.png')).not.toBeInTheDocument());
		expect(screen.getByTitle('dance.gif')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('tab', { name: /filter_media/ }));
		await waitFor(() => expect(screen.queryByTitle('dance.gif')).not.toBeInTheDocument());
		expect(screen.getByTitle('holiday.png')).toBeInTheDocument();
	});

	it('filters loaded items by name without accents or case', async () => {
		renderTab();
		await screen.findByText('Budget.pdf');
		fireEvent.change(screen.getByLabelText(/channel.files.search/), { target: { value: 'BUDGET' } });
		expect(screen.getByText('Budget.pdf')).toBeInTheDocument();
		expect(screen.queryByText('voice-note')).not.toBeInTheDocument();
	});

	it('shows a titled empty state with a hint when the channel has no files', async () => {
		pages.empty = true;
		renderTab();
		expect(await screen.findByText('channel.files.empty')).toBeInTheDocument();
		expect(screen.getByText('channel.files.empty_hint')).toBeInTheDocument();
		// Only elements inside the tab, never a stray text node between them.
		const strayText = [...screen.getByTestId('channel-files').childNodes].filter((n) => n.nodeType === Node.TEXT_NODE);
		expect(strayText).toHaveLength(0);
	});

	it('does not flash the empty state while the first page loads', async () => {
		renderTab();
		expect(screen.queryByText('channel.files.empty')).not.toBeInTheDocument();
		await screen.findByText('Budget.pdf');
		expect(screen.queryByText('channel.files.empty')).not.toBeInTheDocument();
	});

	describe('Links tab', () => {
		const link = (id: string, sent_at: string, text: string, links: string[]) => ({
			id,
			sender_id: 'u1',
			sent_at,
			type: 'text',
			text,
			links,
			kinds: ['link'],
		});

		it('lists the links newest first with domain, url, sender and snippet, and does not ask the server for files', async () => {
			history.view.entries = [
				link('m2', '2026-02-02T10:00:00Z', 'newer https://docs.example.com/guide', ['https://docs.example.com/guide']),
				link('m1', '2026-02-01T10:00:00Z', 'older one', ['https://www.other.org/x']),
			];
			renderTab();
			await screen.findByText('Budget.pdf');
			const calls = pages.calls.length;
			fireEvent.click(screen.getByRole('tab', { name: /filter_links/ }));
			expect(history.enabledCalls.at(-1)).toBe(true);

			const rows = await screen.findAllByRole('listitem');
			expect(rows).toHaveLength(2);
			expect(rows[0]).toHaveTextContent('docs.example.com');
			expect(rows[0]).toHaveTextContent('https://docs.example.com/guide');
			expect(rows[0]).toHaveTextContent('Alice');
			expect(rows[0]).toHaveTextContent('newer https://docs.example.com/guide');
			expect(rows[1]).toHaveTextContent('other.org');
			// Links never go through the files endpoint.
			expect(pages.calls.length).toBe(calls);
			// A link opens in a new tab without leaking the opener.
			const a = rows[0].querySelector('a[href="https://docs.example.com/guide"]');
			expect(a).toHaveAttribute('target', '_blank');
			expect(a?.getAttribute('rel')).toContain('noopener');
		});

		it('filters by the search box and jumps to the message', async () => {
			history.view.entries = [
				link('m2', '2026-02-02T10:00:00Z', 'newer', ['https://docs.example.com/guide']),
				link('m1', '2026-02-01T10:00:00Z', 'older', ['https://other.org/x']),
			];
			const jump = vi.fn();
			renderTab({ onJumpToMessage: jump });
			fireEvent.click(screen.getByRole('tab', { name: /filter_links/ }));
			fireEvent.change(screen.getByLabelText(/search_links/), { target: { value: 'OTHER' } });
			expect(screen.getAllByRole('listitem')).toHaveLength(1);
			fireEvent.click(screen.getByRole('button', { name: /links_jump/ }));
			expect(jump).toHaveBeenCalledWith('m1');
		});

		it('shows the empty state once the scan found nothing', async () => {
			renderTab();
			fireEvent.click(screen.getByRole('tab', { name: /filter_links/ }));
			expect(await screen.findByText('channel.files.links_empty')).toBeInTheDocument();
		});
	});
});
