import { describe, expect, it, vi } from 'vitest';
import { render } from '@testing-library/react';

vi.mock('react-i18next', async (orig) => ({ ...(await orig<typeof import('react-i18next')>()), useTranslation: () => ({ t: (k: string) => k }) }));

import { LinkPreviewCard } from './link-preview-card';
import { buildPreview, encodePreview } from '@/lib/link-preview';
import { useCryptoStore } from '@/store/crypto.slice';

const key = crypto.getRandomValues(new Uint8Array(32));
useCryptoStore.setState({ channelKeys: new Map([['c1', key]]) });

describe('LinkPreviewCard', () => {
	it('renders site, title and description from the decrypted payload as a safe external link', async () => {
		const blob = await encodePreview(buildPreview('https://example.com/a', { site: 'Example', title: 'Title', desc: 'Desc' }), key);
		const { findByTestId, getByText } = render(<LinkPreviewCard channelId="c1" blob={blob} text="read https://example.com/a now" />);
		const card = await findByTestId('link-preview-card');
		expect(card.getAttribute('href')).toBe('https://example.com/a');
		expect(card.getAttribute('rel')).toBe('noopener noreferrer nofollow');
		expect(card.getAttribute('target')).toBe('_blank');
		expect(getByText('Example')).toBeTruthy();
		expect(getByText('Title')).toBeTruthy();
		expect(getByText('Desc')).toBeTruthy();
	});

	it('shows nothing once the first link of the text changed, or for a blob it cannot read', async () => {
		const blob = await encodePreview(buildPreview('https://example.com/a', { title: 'Title' }), key);
		const stale = render(<LinkPreviewCard channelId="c1" blob={blob} text="https://other.example" />);
		const bad = render(<LinkPreviewCard channelId="c1" blob="AAAA" text="https://example.com/a" />);
		await new Promise((r) => setTimeout(r, 50));
		expect(stale.queryByTestId('link-preview-card')).toBeNull();
		expect(bad.queryByTestId('link-preview-card')).toBeNull();
	});
});
