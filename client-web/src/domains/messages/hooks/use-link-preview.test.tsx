import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, renderHook } from '@testing-library/react';

const fetchPage = vi.fn();
vi.mock('../utils/link-preview-fetch', async (orig) => ({
	...(await orig<typeof import('../utils/link-preview-fetch')>()),
	fetchPage: (...a: unknown[]) => fetchPage(...a),
}));
vi.mock('react-i18next', async (orig) => ({ ...(await orig<typeof import('react-i18next')>()), useTranslation: () => ({ t: (k: string) => k }) }));

import { clearLinkPreviewCache, PREVIEW_CACHE_TTL_MS, PREVIEW_DEBOUNCE_MS, useLinkPreview } from './use-link-preview';
import { LinkPreviewChip } from '../components/link-preview-chip';
import { decodePreview } from '@/lib/link-preview';

const key = crypto.getRandomValues(new Uint8Array(32));

beforeEach(() => {
	vi.useFakeTimers();
	clearLinkPreviewCache();
	fetchPage.mockReset();
	fetchPage.mockResolvedValue({ title: 'Hello', desc: 'World', site: 'Example' });
});
afterEach(() => vi.useRealTimers());

async function settle() {
	await act(async () => {
		await vi.advanceTimersByTimeAsync(PREVIEW_DEBOUNCE_MS + 10);
	});
}

describe('useLinkPreview', () => {
	it('fetches only the first link, after a pause, and shows it', async () => {
		const { result } = renderHook(() => useLinkPreview('c1', 'a https://a.com and https://b.com', true, true));
		expect(result.current.status).toBe('loading');
		expect(fetchPage).not.toHaveBeenCalled();
		await settle();
		expect(fetchPage).toHaveBeenCalledTimes(1);
		expect(fetchPage).toHaveBeenCalledWith('https://a.com', true);
		expect(result.current.status).toBe('ready');
		expect(result.current.page?.title).toBe('Hello');
	});

	it('does nothing without a link or when inactive', async () => {
		const none = renderHook(() => useLinkPreview('c1', 'plain', true, true));
		const off = renderHook(() => useLinkPreview('c1', 'https://a.com', false, true));
		await settle();
		expect(fetchPage).not.toHaveBeenCalled();
		expect(none.result.current.url).toBeNull();
		expect(off.result.current.url).toBeNull();
		expect(await off.result.current.buildForSend('https://a.com', key)).toBeUndefined();
	});

	it('builds an encrypted payload at send time and the x drops it', async () => {
		const { result } = renderHook(() => useLinkPreview('c1', 'https://a.com', true, true));
		await settle();
		const blob = await result.current.buildForSend('https://a.com', key);
		expect(blob).toBeTruthy();
		expect(await decodePreview(blob, key)).toMatchObject({ url: 'https://a.com', title: 'Hello', desc: 'World', site: 'Example' });

		act(() => result.current.dismiss());
		expect(result.current.url).toBeNull();
		expect(await result.current.buildForSend('https://a.com', key)).toBeUndefined();
	});

	it('sends without a preview when the page had nothing to show', async () => {
		fetchPage.mockResolvedValue(null);
		const { result } = renderHook(() => useLinkPreview('c1', 'https://dead.example', true, true));
		await settle();
		expect(result.current.status).toBe('idle');
		expect(await result.current.buildForSend('https://dead.example', key)).toBeUndefined();
	});

	it('does not remember a transient failure: retyping the link fetches again', async () => {
		const { TransientPreviewError } = await import('../utils/link-preview-fetch');
		fetchPage.mockRejectedValueOnce(new TransientPreviewError('429'));
		const { result, rerender } = renderHook(({ text }) => useLinkPreview('c1', text, true, true), { initialProps: { text: 'https://a.com' } });
		await settle();
		expect(result.current.status).toBe('idle');
		rerender({ text: 'plain' });
		rerender({ text: 'https://a.com' });
		await settle();
		expect(fetchPage).toHaveBeenCalledTimes(2);
		expect(result.current.status).toBe('ready');
	});

	it('remembers a definitive "no preview" until the cache entry expires', async () => {
		fetchPage.mockResolvedValue(null);
		const { rerender } = renderHook(({ text }) => useLinkPreview('c1', text, true, true), { initialProps: { text: 'https://dead.example' } });
		await settle();
		rerender({ text: 'plain' });
		rerender({ text: 'https://dead.example' });
		await settle();
		expect(fetchPage).toHaveBeenCalledTimes(1);

		await act(async () => {
			await vi.advanceTimersByTimeAsync(PREVIEW_CACHE_TTL_MS + 1);
		});
		rerender({ text: 'plain' });
		rerender({ text: 'https://dead.example' });
		await settle();
		expect(fetchPage).toHaveBeenCalledTimes(2);
	});
});

describe('LinkPreviewChip', () => {
	it('shows the title with an x that removes the preview', () => {
		const onRemove = vi.fn();
		const { getByLabelText, getByText } = render(
			<LinkPreviewChip url="https://a.com" status="ready" page={{ title: 'Hello' }} onRemove={onRemove} />,
		);
		expect(getByText('Hello')).toBeTruthy();
		fireEvent.click(getByLabelText('linkPreview.remove'));
		expect(onRemove).toHaveBeenCalledOnce();
	});

	it('shows a loading label while fetching', () => {
		const { getByText } = render(<LinkPreviewChip url="https://a.com" status="loading" page={null} onRemove={() => {}} />);
		expect(getByText('linkPreview.loading')).toBeTruthy();
	});
});
