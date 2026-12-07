import { afterEach, describe, expect, it } from 'vitest';
import { act, render } from '@testing-library/react';

import i18n from '@/i18n';
import { useAppStore } from '@/store/app.slice';
import { ScrollArea } from './scroll-area';

function rootDir(container: HTMLElement) {
	return container.firstElementChild?.getAttribute('dir');
}

describe('ScrollArea direction', () => {
	afterEach(async () => {
		await act(() => i18n.changeLanguage('en'));
		useAppStore.setState({ layoutDirection: 'ltr' });
	});

	it('is left-to-right by default', () => {
		const { container } = render(<ScrollArea>row</ScrollArea>);
		expect(rootDir(container)).toBe('ltr');
	});

	it("follows the Right to left setting instead of Radix's built-in ltr default", () => {
		useAppStore.setState({ layoutDirection: 'rtl' });
		const { container } = render(<ScrollArea>row</ScrollArea>);
		expect(rootDir(container)).toBe('rtl');
	});

	it('ignores the language: Arabic and Farsi stay left-to-right under Left to right', async () => {
		for (const lang of ['ar', 'fa']) {
			await act(() => i18n.changeLanguage(lang));
			const { container } = render(<ScrollArea>row</ScrollArea>);
			expect(rootDir(container)).toBe('ltr');
		}
	});

	it('lets a caller force a direction', () => {
		useAppStore.setState({ layoutDirection: 'ltr' });
		const { container } = render(<ScrollArea dir="rtl">row</ScrollArea>);
		expect(rootDir(container)).toBe('rtl');
	});
});
