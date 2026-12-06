import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({ t: (k: string, o?: { title?: string }) => (o?.title ? `${k}:${o.title}` : k) }),
}));
const apiGifs = vi.fn();
vi.mock('../api/gifs.api', () => ({
	apiGifs: (...a: unknown[]) => apiGifs(...a),
	gifKeys: { list: (q: string) => ['gifs', 'list', q] },
}));
vi.mock('@/domains/auth/api/use-get-server-info', () => ({
	useGetServerInfo: () => ({ data: { gifs: { provider: 'giphy', attribution: 'Powered by GIPHY' } } }),
}));
vi.mock('@/domains/emoji/hooks/use-emoji', () => ({ useAnimatedEnabled: () => true }));
vi.mock('../utils/gif-media', () => ({ useGifPreview: (id: string) => `blob:preview-${id}` }));
vi.mock('@/hooks/use-element-size', () => ({ useElementSize: () => [{ current: null }, { width: 360, height: 400 }] }));
vi.mock('../utils/gif-still', () => ({ useStillFrame: () => null }));

import { GifPanel } from './gif-panel';

const g = (id: string, title = id) => ({ id, title, width: 200, height: 150 });

function renderPanel(onSend = vi.fn()) {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	render(
		<QueryClientProvider client={client}>
			<GifPanel onSend={onSend} />
		</QueryClientProvider>,
	);
	return onSend;
}

let ioCallback: ((e: { isIntersecting: boolean }[]) => void) | null = null;

beforeEach(() => {
	apiGifs.mockReset();
	ioCallback = null;
	vi.stubGlobal(
		'IntersectionObserver',
		class {
			constructor(cb: (e: { isIntersecting: boolean }[]) => void) {
				ioCallback = cb;
			}
			observe() {}
			disconnect() {}
		},
	);
});
afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

describe('GifPanel', () => {
	it('shows trending GIFs, the provider credit and sends the tapped one', async () => {
		apiGifs.mockResolvedValue({ results: [g('a', 'happy cat'), g('b')] });
		const onSend = renderPanel();
		expect(apiGifs).toHaveBeenCalledWith('', undefined);
		const tile = await screen.findByRole('button', { name: 'gifs.send_title:happy cat' });
		expect(screen.getByText('Powered by GIPHY')).toBeInTheDocument();
		expect(screen.getByText('gifs.trending')).toBeInTheDocument();
		fireEvent.click(tile);
		expect(onSend).toHaveBeenCalledWith(expect.objectContaining({ id: 'a' }));
	});

	it('shows loading placeholders first', () => {
		apiGifs.mockReturnValue(new Promise(() => {}));
		renderPanel();
		expect(screen.getAllByTestId('gif-skeleton').length).toBeGreaterThan(0);
	});

	it('debounces typing into one search request', async () => {
		apiGifs.mockResolvedValue({ results: [g('a')] });
		renderPanel();
		await screen.findByRole('button', { name: /gifs.send/ });
		vi.useFakeTimers();
		const box = screen.getByRole('searchbox');
		fireEvent.change(box, { target: { value: 'c' } });
		fireEvent.change(box, { target: { value: 'ca' } });
		fireEvent.change(box, { target: { value: 'cat' } });
		expect(apiGifs).toHaveBeenCalledTimes(1); // only the trending load so far
		await act(async () => {
			await vi.advanceTimersByTimeAsync(400);
		});
		expect(apiGifs).toHaveBeenCalledTimes(2);
		expect(apiGifs).toHaveBeenLastCalledWith('cat', undefined);
	});

	it('shows the empty state when nothing matches', async () => {
		apiGifs.mockResolvedValue({ results: [] });
		renderPanel();
		expect(await screen.findByText('gifs.empty')).toBeInTheDocument();
	});

	it('shows an error with a retry that loads again', async () => {
		apiGifs.mockRejectedValueOnce(new Error('boom')).mockResolvedValueOnce({ results: [g('a')] });
		renderPanel();
		expect(await screen.findByText('gifs.error')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'gifs.retry' }));
		expect(await screen.findByRole('button', { name: /gifs.send/ })).toBeInTheDocument();
	});

	it('loads the next page when the end of the list scrolls into view', async () => {
		apiGifs.mockResolvedValueOnce({ results: [g('a')], next: '24' }).mockResolvedValueOnce({ results: [g('b')] });
		renderPanel();
		await screen.findByRole('button', { name: /gifs.send/ });
		await waitFor(() => expect(ioCallback).not.toBeNull());
		await act(async () => ioCallback!([{ isIntersecting: true }]));
		await waitFor(() => expect(apiGifs).toHaveBeenCalledWith('', '24'));
		await waitFor(() => expect(screen.getAllByRole('button', { name: /gifs.send/ })).toHaveLength(2));
	});

	it('moves between tiles with the arrow keys and from the search box', async () => {
		apiGifs.mockResolvedValue({ results: [g('a'), g('b'), g('c')] });
		renderPanel();
		const tiles = await screen.findAllByRole('button', { name: /gifs.send/ });
		const box = screen.getByRole('searchbox');
		box.focus();
		fireEvent.keyDown(box, { key: 'ArrowDown' });
		expect(tiles[0]).toHaveFocus();
		fireEvent.keyDown(tiles[0], { key: 'ArrowRight' });
		expect(tiles[1]).toHaveFocus();
		fireEvent.keyDown(tiles[1], { key: 'End' });
		expect(tiles[2]).toHaveFocus();
		fireEvent.keyDown(tiles[2], { key: 'Home' });
		fireEvent.keyDown(tiles[0], { key: 'ArrowUp' });
		expect(box).toHaveFocus();
	});

	it('clears the search box with Escape before the panel would close', async () => {
		apiGifs.mockResolvedValue({ results: [g('a')] });
		renderPanel();
		await screen.findByRole('button', { name: /gifs.send/ });
		const box = screen.getByRole('searchbox') as HTMLInputElement;
		fireEvent.change(box, { target: { value: 'dog' } });
		fireEvent.keyDown(box, { key: 'Escape' });
		expect(box.value).toBe('');
	});
});
