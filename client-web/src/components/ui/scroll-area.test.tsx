import { afterEach, describe, expect, it } from 'vitest';
import { act, render } from '@testing-library/react';

import i18n from '@/i18n';
import { ScrollArea } from './scroll-area';

function rootDir(container: HTMLElement) {
	return container.firstElementChild?.getAttribute('dir');
}

describe('ScrollArea direction', () => {
	afterEach(async () => {
		await act(() => i18n.changeLanguage('en'));
	});

	it('is left-to-right in a left-to-right language', () => {
		const { container } = render(<ScrollArea>row</ScrollArea>);
		expect(rootDir(container)).toBe('ltr');
	});

	it('follows an RTL language instead of Radix\'s built-in ltr default', async () => {
		await act(() => i18n.changeLanguage('ar'));
		const { container } = render(<ScrollArea>row</ScrollArea>);
		expect(rootDir(container)).toBe('rtl');
	});

	it('keeps Farsi left-to-right, as the product decision for that language says', async () => {
		await act(() => i18n.changeLanguage('fa'));
		const { container } = render(<ScrollArea>row</ScrollArea>);
		expect(rootDir(container)).toBe('ltr');
	});

	it('lets a caller force a direction', async () => {
		await act(() => i18n.changeLanguage('ar'));
		const { container } = render(<ScrollArea dir="ltr">row</ScrollArea>);
		expect(rootDir(container)).toBe('ltr');
	});
});
