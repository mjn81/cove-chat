import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';

vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
let animated = true;
vi.mock('@/domains/emoji/hooks/use-emoji', () => ({ useAnimatedEnabled: () => animated }));
vi.mock('../utils/gif-still', () => ({ useStillFrame: (_src: string, paused: boolean) => (paused ? 'data:image/png;base64,STILL' : null) }));

import { GifImage } from './gif-image';

beforeEach(() => {
	animated = true;
});

describe('GifImage', () => {
	it('plays by itself and offers no controls when motion is allowed', () => {
		render(<GifImage src="blob:gif" alt="cat" />);
		expect(screen.getByRole('img', { name: 'cat' })).toHaveAttribute('src', 'blob:gif');
		expect(screen.queryByRole('button')).toBeNull();
	});

	it('shows the first frame behind a play button under reduced motion, and plays on tap', () => {
		animated = false;
		render(<GifImage src="blob:gif" alt="cat" />);
		expect(screen.getByRole('img', { name: 'cat' })).toHaveAttribute('src', 'data:image/png;base64,STILL');
		const play = screen.getByRole('button', { name: 'gifs.play' });
		fireEvent.click(play);
		expect(screen.getByRole('img', { name: 'cat' })).toHaveAttribute('src', 'blob:gif');
		fireEvent.click(screen.getByRole('button', { name: 'gifs.pause' }));
		expect(screen.getByRole('img', { name: 'cat' })).toHaveAttribute('src', 'data:image/png;base64,STILL');
	});

	it('does not let the tap reach the bubble that would open the viewer', () => {
		animated = false;
		const outer = vi.fn();
		render(
			<div onClick={outer}>
				<GifImage src="blob:gif" alt="cat" />
			</div>,
		);
		fireEvent.click(screen.getByRole('button', { name: 'gifs.play' }));
		expect(outer).not.toHaveBeenCalled();
	});
});
