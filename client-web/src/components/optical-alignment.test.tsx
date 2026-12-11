import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { IconGlobe } from '@cove-suite/icons';

import { ChannelInitialsAvatar, IconAvatar } from './Avatar';
import { ListRow, ROW_SUBTITLE_CLASS, ROW_TEXT_CLASS, ROW_TITLE_CLASS } from '@cove-suite/ui';
import { HashMark, SearchRow } from '@/domains/channels/components/search-rows';

describe('optical alignment contract', () => {
	it('initials avatars centre their glyph with the shared avatar-glyph class', () => {
		const { container } = render(<ChannelInitialsAvatar name="Weekend trip" size={36} />);
		const avatar = container.firstElementChild as HTMLElement;
		expect(avatar).toHaveClass('avatar-glyph');
		expect(avatar).toHaveTextContent('WT');
		expect(avatar.dataset.script).toBeUndefined();
	});

	it('flags Arabic-script initials so they get their own optical shift', () => {
		const { container } = render(<ChannelInitialsAvatar name="فريق التصميم" size={36} />);
		expect((container.firstElementChild as HTMLElement).dataset.script).toBe('arabic');
	});

	it('icon avatars use an even icon size so the icon lands on whole pixels', () => {
		for (const size of [16, 18, 24, 30, 36, 40]) {
			const { container, unmount } = render(<IconAvatar icon={IconGlobe} size={size} />);
			const px = Number(container.querySelector('svg')?.getAttribute('width'));
			expect(px % 2).toBe(0);
			unmount();
		}
	});

	it('ListRow stacks a 20px title over a 16px subtitle in one centred block with a 12px avatar gap', () => {
		render(<ListRow leading={<i />} title="Weekend trip" subtitle="4 members" />);
		expect(screen.getByText('Weekend trip')).toHaveClass(...ROW_TITLE_CLASS.split(' '));
		expect(screen.getByText('4 members')).toHaveClass(...ROW_SUBTITLE_CLASS.split(' '));
		expect(ROW_TITLE_CLASS).toContain('leading-5');
		expect(ROW_SUBTITLE_CLASS).toContain('leading-4');
		expect(ROW_SUBTITLE_CLASS).toContain('mt-0.5');
		const row = screen.getByText('Weekend trip').closest('div') as HTMLElement;
		expect(row).toHaveClass('items-center', 'gap-3');
		expect(screen.getByText('Weekend trip').parentElement).toHaveClass(...ROW_TEXT_CLASS.split(' '));
	});

	it('SearchRow shares the same text block and keeps its trailing hint centred', () => {
		render(
			<SearchRow leading={<i />} titleIcon={<HashMark />} title="general" subtitle="Chat" selected onClick={() => {}} onHover={() => {}} />,
		);
		expect(screen.getByText('Chat')).toHaveClass('leading-4');
		expect(screen.getByText('Chat').parentElement).toHaveClass('justify-center');
		expect(screen.getByText('#')).toHaveClass('me-1.5');
	});
});
