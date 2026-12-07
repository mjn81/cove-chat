import { afterEach, describe, expect, it } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import { useDirection } from '@radix-ui/react-direction';

import i18n from '@/i18n';
import { useAppStore } from '@/store/app.slice';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { AppDirection } from './app-direction';

function Probe() {
	return <span data-testid="dir">{useDirection()}</span>;
}

describe('AppDirection with real Radix primitives', () => {
	afterEach(async () => {
		await act(() => i18n.changeLanguage('en'));
	});

	// Guards the silent failure where package.json and Radix resolve two copies of @radix-ui/react-direction: the
	// provider then writes to a context Tabs never reads, and Tabs stays "ltr" in Arabic.
	it('makes Radix Tabs rtl in Arabic and ltr again in English', async () => {
		await act(() => i18n.changeLanguage('ar'));
		render(
			<AppDirection>
				<Tabs defaultValue="a">
					<TabsList>
						<TabsTrigger value="a">A</TabsTrigger>
					</TabsList>
					<TabsContent value="a">body</TabsContent>
				</Tabs>
			</AppDirection>,
		);
		const list = screen.getByRole('tablist');
		expect(list.parentElement).toHaveAttribute('dir', 'rtl');
		await act(() => i18n.changeLanguage('en'));
		expect(list.parentElement).toHaveAttribute('dir', 'ltr');
	});
});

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

	it('applies a forced layout direction instantly to Radix and <html dir>, whatever the language', async () => {
		render(
			<AppDirection>
				<Probe />
			</AppDirection>,
		);
		await act(async () => useAppStore.getState().setLayoutDirection('rtl'));
		expect(screen.getByTestId('dir')).toHaveTextContent('rtl');
		expect(document.documentElement.dir).toBe('rtl');
		await act(() => i18n.changeLanguage('ar'));
		await act(async () => useAppStore.getState().setLayoutDirection('ltr'));
		expect(screen.getByTestId('dir')).toHaveTextContent('ltr');
		expect(document.documentElement.dir).toBe('ltr');
		await act(async () => useAppStore.getState().setLayoutDirection('language'));
		expect(document.documentElement.dir).toBe('rtl');
		await act(() => i18n.changeLanguage('en'));
		expect(document.documentElement.dir).toBe('ltr');
	});
});
