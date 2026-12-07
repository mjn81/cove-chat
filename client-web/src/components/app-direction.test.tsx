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
		await act(async () => useAppStore.getState().setLayoutDirection('ltr'));
	});

	// Guards the silent failure where package.json and Radix resolve two copies of @radix-ui/react-direction: the
	// provider then writes to a context Tabs never reads, and Tabs stays "ltr" in Arabic.
	it('makes Radix Tabs rtl with the Right to left setting and ltr again with Left to right', async () => {
		await act(async () => useAppStore.getState().setLayoutDirection('rtl'));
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
		await act(async () => useAppStore.getState().setLayoutDirection('ltr'));
		expect(list.parentElement).toHaveAttribute('dir', 'ltr');
	});
});

describe('AppDirection', () => {
	afterEach(async () => {
		await act(() => i18n.changeLanguage('en'));
		await act(async () => useAppStore.getState().setLayoutDirection('ltr'));
	});

	it('hands left-to-right to Radix primitives by default', () => {
		render(
			<AppDirection>
				<Probe />
			</AppDirection>,
		);
		expect(screen.getByTestId('dir')).toHaveTextContent('ltr');
	});

	it('keeps the layout left-to-right in RTL languages (Arabic, Farsi) and flags the mismatch', async () => {
		render(
			<AppDirection>
				<Probe />
			</AppDirection>,
		);
		await act(() => i18n.changeLanguage('ar'));
		expect(screen.getByTestId('dir')).toHaveTextContent('ltr');
		expect(document.documentElement.dir).toBe('ltr');
		expect(document.documentElement).toHaveAttribute('data-layout-mismatch');
		await act(() => i18n.changeLanguage('fa'));
		expect(document.documentElement.dir).toBe('ltr');
		expect(document.documentElement).toHaveAttribute('data-layout-mismatch');
		await act(() => i18n.changeLanguage('en'));
		expect(document.documentElement).not.toHaveAttribute('data-layout-mismatch');
	});

	it('Arabic with Right to left matches (no mismatch); English with Right to left mismatches', async () => {
		render(
			<AppDirection>
				<Probe />
			</AppDirection>,
		);
		await act(async () => useAppStore.getState().setLayoutDirection('rtl'));
		await act(() => i18n.changeLanguage('ar'));
		expect(document.documentElement.dir).toBe('rtl');
		expect(document.documentElement).not.toHaveAttribute('data-layout-mismatch');
		await act(() => i18n.changeLanguage('en'));
		expect(document.documentElement.dir).toBe('rtl');
		expect(document.documentElement).toHaveAttribute('data-layout-mismatch');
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
	});
});
