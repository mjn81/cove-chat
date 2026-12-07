import { describe, expect, it, vi } from 'vitest';
import { render } from '@testing-library/react';
import type { ReactNode } from 'react';

vi.mock('@/domains/emoji/hooks/use-emoji', () => ({ useAnimatedEnabled: () => true }));
vi.mock('@/domains/gifs/utils/gif-still', () => ({ useStillFrame: () => null }));
vi.mock('@/components/media-viewer', () => ({ MediaViewer: () => null }));
vi.mock('@/utils/locale', () => ({ formatPercent: (n: number) => String(n), upperForUi: (s: string) => s }));
vi.mock('@/components/Chat/File/CustomVideoPlayer', () => ({ CustomVideoPlayer: () => null }));
vi.mock('@/lib/voicePlayer', () => ({ voicePlayer: { togglePlay: () => {}, play: () => {} } }));
vi.mock('@/hooks/useVoicePlayer', () => ({
	useVoicePlayer: () => ({ track: null, isPlaying: false, isLoading: false, currentTime: 0, duration: 0 }),
}));

import { BUBBLE_FORBIDDEN_CHROME, BubbleContext, type BubbleContextValue } from './bubble-context';
import { VoiceBubble } from '@/components/Chat/File/VoiceBubble';
import { GenericFileBubble } from '@/components/Chat/File/GenericFileBubble';
import { ImageVideoBubble } from '@/components/Chat/File/ImageVideoBubble';
import { PreviewCardView } from './link-preview-card';

const ctx = (own: boolean): BubbleContextValue => ({ time: <span>12:00</span>, claim: () => {}, hasHeader: false, own });

const inBubble = (node: ReactNode, own = false) => render(<BubbleContext.Provider value={ctx(own)}>{node}</BubbleContext.Provider>);

/** Every class token that is a border, a shadow, a ring or a card-like background. */
function chrome(container: HTMLElement): string[] {
	const found: string[] = [];
	for (const el of Array.from(container.querySelectorAll('*'))) {
		// Icon chips and controls may fill themselves; they opt out explicitly.
		if (el.hasAttribute('data-bubble-chrome-ok')) continue;
		const cls = el.getAttribute('class') ?? '';
		const m = BUBBLE_FORBIDDEN_CHROME.exec(cls);
		if (m) found.push(`${el.tagName.toLowerCase()}.${m[2]}`);
	}
	return found;
}

describe('components inside a message bubble draw no border, card background or shadow of their own', () => {
	it.each([false, true])('voice note (own: %s)', (own) => {
		const { container } = inBubble(
			<VoiceBubble meta={{ file_id: 'f1', mime: 'audio/ogg', size: 10, nonce: 'n', duration: 7 }} channelId="c" waveform={null} handleDownload={() => {}} />,
			own,
		);
		expect(container.querySelector('[data-testid="voice-bubble"]')).not.toBeNull();
		expect(chrome(container)).toEqual([]);
	});

	it('voice note shows a waveform even when the file carries none', () => {
		const { container } = inBubble(
			<VoiceBubble meta={{ file_id: 'f1', mime: 'audio/ogg', size: 10, nonce: 'n' }} channelId="c" waveform={null} handleDownload={() => {}} />,
		);
		expect(container.querySelectorAll('[data-testid="voice-bubble"] .rounded-full.w-\\[3px\\]').length).toBeGreaterThan(10);
	});

	it('file card', () => {
		const { container } = inBubble(
			<GenericFileBubble meta={{ name: 'a.pdf', size: 2048, mime: 'application/pdf' }} isDecrypting={false} progress={0} handleDownload={() => {}} />,
		);
		expect(container.querySelector('[data-testid="file-bubble"]')).not.toBeNull();
		expect(chrome(container)).toEqual([]);
	});

	it('picture', () => {
		const { container } = inBubble(
			<ImageVideoBubble
				meta={{ mime: 'image/png', name: 'p.png', size: 1000 }}
				thumbUrl="blob:t"
				fullUrl="blob:f"
				isDecrypting={false}
				progress={0}
				handleDownload={() => {}}
				handleFullscreen={() => {}}
			/>,
		);
		// The hover controls are small buttons over the picture; the picture's own frame is what must be gone.
		const root = container.firstElementChild as HTMLElement;
		expect(root.className).not.toMatch(/\bborder\b|rounded-lg/);
	});

	it('link preview: an accent bar and the text, no box', () => {
		const { container } = inBubble(
			<PreviewCardView preview={{ url: 'https://example.com/x', site: 'Example', title: 'Title', desc: 'Text' } as never} thumb={null} />,
		);
		const card = container.querySelector('[data-testid="link-preview-card"]') as HTMLElement;
		expect(card.className).toContain('border-s-[3px]');
		expect(card.className).not.toMatch(/\bbg-|rounded|\bp-2\b/);
	});
});

describe('Rows layout keeps the framed look', () => {
	it('file card keeps its border outside a bubble', () => {
		const { container } = render(
			<GenericFileBubble meta={{ name: 'a.pdf', size: 2048, mime: 'application/pdf' }} isDecrypting={false} progress={0} handleDownload={() => {}} />,
		);
		expect(chrome(container).length).toBeGreaterThan(0);
	});
});
