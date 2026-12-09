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
				entry('6', 'video/mp4', 'file', 'clip.mp4'),
			],
			next_cursor: 'p2',
		};
	}),
}));

vi.mock('@/ws', () => ({
	// Stands in for the real channel-key decryption: the body is a JSON file description.
	decryptMessage: vi.fn(async (m: { ciphertext: string }) =>
		JSON.stringify({ name: m.ciphertext, size: 2048, ...(m.ciphertext === 'clip.mp4' ? { duration: 75 } : {}) }),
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

	it('opens on Media: square tiles under a month header, with the duration of a video', async () => {
		renderTab();
		expect(await screen.findByTitle('holiday.png')).toBeInTheDocument();
		expect(screen.getByTitle('clip.mp4')).toHaveTextContent('1:15');
		// A GIF is not ordinary media, and documents are on the Files tab.
		expect(screen.queryByTitle('dance.gif')).not.toBeInTheDocument();
		expect(screen.queryByText('Budget.pdf')).not.toBeInTheDocument();
		expect(screen.getByRole('heading', { name: /2026/ })).toBeInTheDocument();
		expect(pages.calls[0]).toEqual({ kind: undefined, cursor: undefined });
	});

	it('lists files as rows with name, size and date, and pages with Load more', async () => {
		renderTab();
		await screen.findByTitle('holiday.png');
		fireEvent.click(screen.getByRole('tab', { name: /^Files$/ }));
		await waitFor(() => expect(screen.getByText('Budget.pdf')).toBeInTheDocument(), { timeout: 4000 });
		expect(screen.getByText('voice-note')).toBeInTheDocument();
		expect(screen.getAllByText(/2 KB/).length).toBeGreaterThan(0);
		await waitFor(() => expect(pages.calls.at(-1)).toEqual({ kind: undefined, cursor: 'p2' }));
		await waitFor(() => expect(screen.getByText('Çağrı raporu.pdf')).toBeInTheDocument(), { timeout: 4000 });
	});

	it('offers only the tabs it is given, in order', async () => {
		const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
		render(
			<QueryClientProvider client={qc}>
				<ChannelFilesTab channelId="c1" filters={['media', 'files', 'links', 'gifs']} />
			</QueryClientProvider>,
		);
		const tabs = screen.getAllByRole('tab').map((t) => t.textContent);
		expect(tabs).toEqual(['Media', 'Files', 'Links', 'GIFs']);
	});

	it('counts GIFs as GIFs: badge in the grid, own tab, and not among ordinary media', async () => {
		renderTab();
		await screen.findByTitle('holiday.png');
		expect(screen.getByTitle('holiday.png')).not.toHaveTextContent('GIF');

		fireEvent.click(screen.getByRole('tab', { name: /^GIFs$/ }));
		await waitFor(() => expect(screen.queryByTitle('holiday.png')).not.toBeInTheDocument());
		expect(screen.getByTitle('dance.gif')).toHaveTextContent('GIF');

		fireEvent.click(screen.getByRole('tab', { name: /^Media$/ }));
		await waitFor(() => expect(screen.queryByTitle('dance.gif')).not.toBeInTheDocument());
		expect(screen.getByTitle('holiday.png')).toBeInTheDocument();
	});

	it('filters loaded items by name without accents or case', async () => {
		renderTab();
		fireEvent.click(screen.getByRole('tab', { name: /^Files$/ }));
		await screen.findByText('Budget.pdf');
		fireEvent.change(screen.getByLabelText(/Search by name/), { target: { value: 'BUDGET' } });
		expect(screen.getByText('Budget.pdf')).toBeInTheDocument();
		expect(screen.queryByText('voice-note')).not.toBeInTheDocument();
	});

	it('shows a titled empty state with a hint when the channel has no files', async () => {
		pages.empty = true;
		renderTab();
		expect(await screen.findByText('No files here yet.')).toBeInTheDocument();
		expect(screen.getByText('Files, voice notes and media shared in this chat show up here.')).toBeInTheDocument();
		// Only elements inside the tab, never a stray text node between them.
		const strayText = [...screen.getByTestId('channel-files').childNodes].filter((n) => n.nodeType === Node.TEXT_NODE);
		expect(strayText).toHaveLength(0);
	});

	it('does not flash the empty state while the first page loads', async () => {
		renderTab();
		expect(screen.queryByText('No files here yet.')).not.toBeInTheDocument();
		await screen.findByTitle('holiday.png');
		expect(screen.queryByText('No files here yet.')).not.toBeInTheDocument();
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
			await screen.findByTitle('holiday.png');
			// The Media tab fills a short grid by fetching the next page on its own; let that finish before counting.
			await waitFor(() => expect(pages.calls.some((c) => c.cursor === 'p2')).toBe(true));
			await new Promise((r) => setTimeout(r, 0));
			const calls = pages.calls.length;
			fireEvent.click(screen.getByRole('tab', { name: /^Links$/ }));
			expect(history.enabledCalls.at(-1)).toBe(true);

			const rows = await screen.findAllByTestId('link-row');
			expect(rows).toHaveLength(2);
			expect(rows[0]).toHaveTextContent('docs.example.com');
						expect(rows[0]).toHaveTextContent('Alice');
			expect(rows[0]).toHaveTextContent('newer');
			expect(rows[0].querySelector('span[aria-hidden]')).toHaveTextContent('D');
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
			fireEvent.click(screen.getByRole('tab', { name: /^Links$/ }));
			fireEvent.change(screen.getByLabelText(/Search links/), { target: { value: 'OTHER' } });
			expect(screen.getAllByTestId('link-row')).toHaveLength(1);
			fireEvent.click(screen.getByRole('button', { name: /Jump to message/ }));
			expect(jump).toHaveBeenCalledWith('m1');
		});

		it('shows only links on the Links tab, never the media grid', async () => {
			history.view.entries = [link('m1', '2026-02-01T10:00:00Z', 'x', ['https://other.org/x'])];
			renderTab();
			await screen.findByTitle('holiday.png');
			fireEvent.click(screen.getByRole('tab', { name: /^Links$/ }));
			await screen.findAllByTestId('link-row');
			expect(screen.queryByTitle('holiday.png')).not.toBeInTheDocument();
		});

		it('shows the empty state once the scan found nothing', async () => {
			renderTab();
			fireEvent.click(screen.getByRole('tab', { name: /^Links$/ }));
			expect(await screen.findByText('No links shared in this chat yet.')).toBeInTheDocument();
		});
	});
});
