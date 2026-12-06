import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';

vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock('@/domains/emoji/hooks/use-emoji', () => ({ useAnimatedEnabled: () => true }));
vi.mock('@/domains/gifs/utils/gif-still', () => ({ useStillFrame: () => null }));
vi.mock('@/components/media-viewer', () => ({ MediaViewer: () => null }));
vi.mock('@/utils/locale', () => ({ formatPercent: (n: number) => String(n) }));
vi.mock('./CustomVideoPlayer', () => ({ CustomVideoPlayer: () => null }));

import { ImageVideoBubble } from './ImageVideoBubble';

const base = {
	thumbUrl: 'blob:thumb',
	fullUrl: 'blob:full',
	isDecrypting: false,
	progress: 0,
	handleDownload: () => {},
	handleFullscreen: () => {},
};

describe('ImageVideoBubble animated images', () => {
	it('shows an animated image with the GIF badge, not as a plain photo', () => {
		render(<ImageVideoBubble {...base} animated meta={{ mime: 'image/webp', name: 'dance.webp', size: 1000 }} />);
		expect(screen.getAllByText('gifs.badge').length).toBeGreaterThan(0);
	});

	it('keeps an ordinary photo without a badge', () => {
		render(<ImageVideoBubble {...base} meta={{ mime: 'image/png', name: 'photo.png', size: 1000 }} />);
		expect(screen.queryByText('gifs.badge')).toBeNull();
	});

	it('badges a not yet opened GIF next to its size', () => {
		render(<ImageVideoBubble {...base} fullUrl={null} animated meta={{ mime: 'image/gif', name: 'a.gif', size: 20_000_000 }} />);
		expect(screen.getByText(/gifs\.badge/)).toBeInTheDocument();
	});
});
