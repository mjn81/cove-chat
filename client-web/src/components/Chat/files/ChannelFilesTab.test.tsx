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

const pages = vi.hoisted(() => ({ calls: [] as Array<{ kind?: string; cursor?: string }> }));

vi.mock('@/api/client', () => ({
	apiChannelFiles: vi.fn(async (_c: string, kind?: string, cursor?: string) => {
		pages.calls.push({ kind, cursor });
		if (cursor === 'p2') {
			return { items: [entry('4', 'application/pdf', 'file', 'Çağrı raporu.pdf')], next_cursor: undefined };
		}
		return {
			items: [
				entry('1', 'image/png', 'file', 'holiday.png'),
				entry('2', 'application/pdf', 'file', 'Budget.pdf'),
				entry('3', 'audio/webm', 'voice', 'voice-note'),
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

vi.mock('../FileBubble', () => ({ FileBubble: () => <div>bubble</div> }));

import { ChannelFilesTab } from './ChannelFilesTab';

function renderTab() {
	const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={qc}>
			<ChannelFilesTab channelId="c1" />
		</QueryClientProvider>,
	);
}

describe('ChannelFilesTab', () => {
	beforeEach(() => {
		pages.calls.length = 0;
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

	it('filters loaded items by name without accents or case', async () => {
		renderTab();
		await screen.findByText('Budget.pdf');
		fireEvent.change(screen.getByLabelText(/channel.files.search/), { target: { value: 'BUDGET' } });
		expect(screen.getByText('Budget.pdf')).toBeInTheDocument();
		expect(screen.queryByText('voice-note')).not.toBeInTheDocument();
	});
});
