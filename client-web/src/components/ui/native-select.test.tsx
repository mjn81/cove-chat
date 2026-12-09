import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { NativeSelect } from './native-select';

describe('NativeSelect', () => {
	it('insets the chevron from the end edge and keeps end padding so text never runs under it', () => {
		const { container } = render(
			<NativeSelect aria-label="x">
				<option>One</option>
			</NativeSelect>,
		);
		const select = screen.getByLabelText('x');
		expect(select.className).toContain('appearance-none');
		expect(select.className).toContain('pe-10');
		const chevron = container.querySelector('svg')!;
		expect(chevron.getAttribute('class')).toContain('end-3');
		expect(chevron.getAttribute('class')).toContain('top-1/2');
		expect(chevron.getAttribute('class')).toContain('pointer-events-none');
	});
});
