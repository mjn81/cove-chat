import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, waitFor } from '@testing-library/react';

vi.mock('react-i18next', async (orig) => ({ ...(await orig<typeof import('react-i18next')>()), useTranslation: () => ({ t: (k: string) => k }) }));

const fetchPage = vi.fn();
vi.mock('../utils/link-preview-fetch', async (orig) => ({ ...(await orig<typeof import('../utils/link-preview-fetch')>()), fetchPage: (...a: unknown[]) => fetchPage(...a) }));
let linkPreview = true;
vi.mock('@/domains/auth/api/use-get-server-info', () => ({ useGetServerInfo: () => ({ data: { link_preview: linkPreview } }) }));

import { FetchedLinkPreviewCard } from './link-preview-card';
import { clearLinkPreviewCache } from '../hooks/use-link-preview';
import { useLinkPreviewSettings } from '../store/link-preview-settings.store';

describe('FetchedLinkPreviewCard (messages without an attached preview)', () => {
	beforeEach(() => {
		fetchPage.mockReset();
		clearLinkPreviewCache();
		linkPreview = true;
		useLinkPreviewSettings.setState({ enabled: true });
	});

	it('fetches the first link of an old message and shows the card with its picture', async () => {
		fetchPage.mockResolvedValue({ site: 'Example', title: 'Example Domain', desc: 'Illustrative', imageBase64: 'AAAA', imageMime: 'image/png' });
		const { findByTestId, container } = render(<FetchedLinkPreviewCard text="see https://example.com/x" />);
		const card = await findByTestId('link-preview-card');
		expect(card.getAttribute('href')).toBe('https://example.com/x');
		expect(card.textContent).toContain('Example Domain');
		expect(container.querySelector('img')?.getAttribute('src')).toBe('data:image/png;base64,AAAA');
		expect(fetchPage).toHaveBeenCalledWith('https://example.com/x', true, true);
	});

	it('does nothing without a link, when the server has previews off, or when the user switched them off', async () => {
		fetchPage.mockResolvedValue({ title: 'T' });
		render(<FetchedLinkPreviewCard text="no link here" />);
		linkPreview = false;
		render(<FetchedLinkPreviewCard text="https://a.example" />);
		linkPreview = true;
		useLinkPreviewSettings.setState({ enabled: false });
		render(<FetchedLinkPreviewCard text="https://b.example" />);
		await new Promise((r) => setTimeout(r, 50));
		expect(fetchPage).not.toHaveBeenCalled();
	});

	it('shows no card when the page has nothing to show', async () => {
		fetchPage.mockResolvedValue(null);
		const { queryByTestId } = render(<FetchedLinkPreviewCard text="https://empty.example" />);
		await waitFor(() => expect(fetchPage).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 20));
		expect(queryByTestId('link-preview-card')).toBeNull();
	});
});
