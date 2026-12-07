import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';

import { StatusPicker } from './status-picker';

describe('StatusPicker', () => {
	it('shows every presence option with its visible name, so it reads without hovering', () => {
		render(<StatusPicker />);
		const radios = screen.getAllByRole('radio');
		expect(radios).toHaveLength(5);
		for (const radio of radios) expect((radio.textContent ?? '').trim().length).toBeGreaterThan(0);
		expect(screen.getByRole('radio', { name: 'Auto' })).toHaveAttribute('aria-checked', 'true');
		expect(screen.getByRole('radio', { name: /Invisible/ })).toHaveAttribute('aria-checked', 'false');
	});
});
