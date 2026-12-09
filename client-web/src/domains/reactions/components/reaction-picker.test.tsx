import { act, fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { ReactionMorePicker } from './reaction-picker';

vi.mock('@/components/EmojiPicker', () => ({
	default: () => <input aria-label="search" />,
}));

const nextFrame = () => act(() => new Promise<void>((resolve) => requestAnimationFrame(() => setTimeout(resolve, 0))));

describe('ReactionMorePicker', () => {
	it('stays open when focus returns to the message row right after it opens (the closing context menu)', async () => {
		const onClose = vi.fn();
		render(
			<>
				<button>row</button>
				<ReactionMorePicker point={{ x: 10, y: 10 }} onPick={() => {}} onClose={onClose} />
			</>,
		);
		// The context menu closing hands focus back to the message row.
		act(() => screen.getByText('row').focus());
		await nextFrame();
		expect(onClose).not.toHaveBeenCalled();
		expect(screen.getByLabelText('search')).toBeInTheDocument();
	});

	it('moves keyboard focus into the picker and closes on Escape', async () => {
		const onClose = vi.fn();
		render(<ReactionMorePicker point={{ x: 10, y: 10 }} onPick={() => {}} onClose={onClose} />);
		await nextFrame();
		expect(screen.getByLabelText('search')).toHaveFocus();
		fireEvent.keyDown(screen.getByLabelText('search'), { key: 'Escape' });
		expect(onClose).toHaveBeenCalled();
	});
});
