import { afterEach, describe, expect, it } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { useDirection } from '@radix-ui/react-direction';

import i18n from '@/i18n';
import { AppDirection } from './app-direction';

function Probe() {
	return <span data-testid="dir">{useDirection()}</span>;
}

describe('AppDirection', () => {
	afterEach(async () => {
		await act(() => i18n.changeLanguage('en'));
	});

	it('hands left-to-right to Radix primitives in a left-to-right language', () => {
		render(
			<AppDirection>
				<Probe />
			</AppDirection>,
		);
		expect(screen.getByTestId('dir')).toHaveTextContent('ltr');
	});

	it('hands right-to-left to Radix primitives in Arabic, and follows a live language change', async () => {
		render(
			<AppDirection>
				<Probe />
			</AppDirection>,
		);
		await act(() => i18n.changeLanguage('ar'));
		expect(screen.getByTestId('dir')).toHaveTextContent('rtl');
		await act(() => i18n.changeLanguage('en'));
		expect(screen.getByTestId('dir')).toHaveTextContent('ltr');
	});
});
