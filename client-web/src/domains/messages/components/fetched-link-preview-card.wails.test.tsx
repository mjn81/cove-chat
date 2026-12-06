import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, waitFor } from '@testing-library/react';

vi.mock('react-i18next', async (orig) => ({ ...(await orig<typeof import('react-i18next')>()), useTranslation: () => ({ t: (k: string) => k }) }));

// Desktop app: a direct (on-device) fetch exists, and must never be used for links in received messages.
vi.mock('@/utils/wails', () => ({ isWails: () => true }));
const directFetch = vi.fn();
vi.mock('@/wailsjs/go/main/App', () => ({ FetchLinkPreview: (...a: unknown[]) => directFetch(...a) }));
const serverFetch = vi.fn();
vi.mock('@/api/client', () => ({ apiLinkPreview: (...a: unknown[]) => serverFetch(...a) }));
let linkPreview = false;
vi.mock('@/domains/auth/api/use-get-server-info', () => ({ useGetServerInfo: () => ({ data: { link_preview: linkPreview } }) }));

import { FetchedLinkPreviewCard } from './link-preview-card';
import { clearLinkPreviewCache } from '../hooks/use-link-preview';
import { useLinkPreviewSettings } from '../store/link-preview-settings.store';

describe('FetchedLinkPreviewCard in the desktop app', () => {
	beforeEach(() => {
		directFetch.mockReset();
		serverFetch.mockReset();
		clearLinkPreviewCache();
		useLinkPreviewSettings.setState({ enabled: true });
	});

	it('fetches nothing when the server has link previews off', async () => {
		linkPreview = false;
		render(<FetchedLinkPreviewCard text="https://tracker.example/pixel" />);
		await new Promise((r) => setTimeout(r, 50));
		expect(directFetch).not.toHaveBeenCalled();
		expect(serverFetch).not.toHaveBeenCalled();
	});

	it('uses only the server route when it is on, never the device', async () => {
		linkPreview = true;
		serverFetch.mockResolvedValue({ site_name: 'Tracker', title: 'Hello', description: '', url: 'https://tracker.example/pixel' });
		const { findByTestId } = render(<FetchedLinkPreviewCard text="https://tracker.example/pixel" />);
		await findByTestId('link-preview-card');
		await waitFor(() => expect(serverFetch).toHaveBeenCalledWith('https://tracker.example/pixel'));
		expect(directFetch).not.toHaveBeenCalled();
	});
});
