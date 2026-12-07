import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, within } from '@testing-library/react';

import i18n from '@/i18n';
import { useAppStore } from '@/store/app.slice';
import { Calendar } from './calendar';

const day = (name: RegExp | string) => screen.getByRole('gridcell', { name });
const focused = () => document.activeElement as HTMLElement;

describe('Calendar', () => {
	beforeEach(() => {
		vi.useFakeTimers({ toFake: ['Date'] });
		vi.setSystemTime(new Date(2026, 9, 15, 10, 0));
	});
	afterEach(() => vi.useRealTimers());

	it('shows the month of the selected day as an ARIA grid with today and the selection marked', () => {
		render(<Calendar value={new Date(2026, 9, 27)} onSelect={() => {}} />);
		const grid = screen.getByRole('grid', { name: 'October 2026' });
		expect(within(grid).getAllByRole('columnheader')).toHaveLength(7);
		expect(within(grid).getAllByRole('row')).toHaveLength(7);
		expect(day(/October 27, 2026/)).toHaveAttribute('aria-selected', 'true');
		expect(day(/October 15, 2026/)).toHaveAttribute('aria-current', 'date');
		expect(day(/October 15, 2026/)).toHaveAttribute('aria-selected', 'false');
	});

	it('starts the week on the locale first day', () => {
		render(<Calendar value={new Date(2026, 9, 27)} onSelect={() => {}} />);
		expect(screen.getAllByRole('columnheader')[0]).toHaveAttribute('aria-label', 'Sunday');
	});

	it('selects a day by click', () => {
		const onSelect = vi.fn();
		render(<Calendar value={new Date(2026, 9, 27)} onSelect={onSelect} />);
		fireEvent.click(day(/October 3, 2026/));
		const picked = onSelect.mock.calls[0][0] as Date;
		expect([picked.getFullYear(), picked.getMonth(), picked.getDate()]).toEqual([2026, 9, 3]);
	});

	it('navigates to the previous and next month', () => {
		render(<Calendar value={new Date(2026, 9, 27)} onSelect={() => {}} />);
		fireEvent.click(screen.getByRole('button', { name: 'Next month' }));
		expect(screen.getByRole('grid', { name: 'November 2026' })).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'Previous month' }));
		fireEvent.click(screen.getByRole('button', { name: 'Previous month' }));
		expect(screen.getByRole('grid', { name: 'September 2026' })).toBeInTheDocument();
	});

	it('jumps to another month and year', () => {
		render(<Calendar value={new Date(2026, 9, 27)} onSelect={() => {}} />);
		fireEvent.click(screen.getByRole('button', { name: /Choose month and year/ }));
		fireEvent.click(screen.getByRole('button', { name: 'Next year' }));
		fireEvent.click(screen.getByRole('button', { name: 'March' }));
		expect(screen.getByRole('grid', { name: 'March 2027' })).toBeInTheDocument();
	});

	it('moves focus with the arrow keys, rolling over month ends', () => {
		render(<Calendar value={new Date(2026, 9, 31)} onSelect={() => {}} autoFocus />);
		expect(focused()).toBe(day(/October 31, 2026/));
		fireEvent.keyDown(focused(), { key: 'ArrowRight' });
		expect(screen.getByRole('grid', { name: 'November 2026' })).toBeInTheDocument();
		expect(focused()).toBe(day(/November 1, 2026/));
		fireEvent.keyDown(focused(), { key: 'ArrowDown' });
		expect(focused()).toBe(day(/November 8, 2026/));
		fireEvent.keyDown(focused(), { key: 'ArrowLeft' });
		expect(focused()).toBe(day(/November 7, 2026/));
		fireEvent.keyDown(focused(), { key: 'ArrowUp' });
		expect(focused()).toBe(day(/October 31, 2026/));
	});

	it('PageUp/PageDown change month and Shift changes year; Home/End go to the week edges', () => {
		render(<Calendar value={new Date(2026, 9, 28)} onSelect={() => {}} autoFocus />);
		fireEvent.keyDown(focused(), { key: 'Home' });
		expect(focused()).toBe(day(/October 25, 2026/)); // Sunday
		fireEvent.keyDown(focused(), { key: 'End' });
		expect(focused()).toBe(day(/October 31, 2026/)); // Saturday
		fireEvent.keyDown(focused(), { key: 'PageDown' });
		expect(focused()).toBe(day(/November 30, 2026/));
		fireEvent.keyDown(focused(), { key: 'PageUp', shiftKey: true });
		expect(focused()).toBe(day(/November 30, 2025/));
	});

	it('Enter picks the focused day', () => {
		const onSelect = vi.fn();
		render(<Calendar value={new Date(2026, 9, 28)} onSelect={onSelect} autoFocus />);
		fireEvent.keyDown(focused(), { key: 'ArrowRight' });
		// A native button turns Enter into a click.
		fireEvent.click(focused());
		expect((onSelect.mock.calls[0][0] as Date).getDate()).toBe(29);
	});

	it('disables days outside min and max, keeps focus inside the range and disables out-of-range months', () => {
		const onSelect = vi.fn();
		render(<Calendar value={new Date(2026, 9, 20)} min={new Date(2026, 9, 10)} max={new Date(2026, 9, 25)} onSelect={onSelect} autoFocus />);
		expect(day(/October 9, 2026/)).toBeDisabled();
		expect(day(/October 26, 2026/)).toBeDisabled();
		expect(day(/October 10, 2026/)).toBeEnabled();
		fireEvent.click(day(/October 26, 2026/));
		expect(onSelect).not.toHaveBeenCalled();
		fireEvent.keyDown(focused(), { key: 'PageDown' });
		expect(focused()).toBe(day(/October 25, 2026/));
		expect(screen.getByRole('button', { name: 'Next month' })).toBeDisabled();
		expect(screen.getByRole('button', { name: 'Previous month' })).toBeDisabled();
	});

	it('Escape leaves the month view without closing anything above', () => {
		const outer = vi.fn();
		render(
			<div onKeyDown={outer}>
				<Calendar value={new Date(2026, 9, 27)} onSelect={() => {}} />
			</div>,
		);
		fireEvent.click(screen.getByRole('button', { name: /Choose month and year/ }));
		fireEvent.keyDown(screen.getByRole('button', { name: 'Next year' }), { key: 'Escape' });
		expect(screen.getByRole('grid', { name: 'October 2026' })).toBeInTheDocument();
		expect(outer).not.toHaveBeenCalled();
	});

	describe('RTL languages', () => {
		afterEach(async () => {
			useAppStore.setState({ layoutDirection: 'language' });
			await i18n.changeLanguage('en');
		});

		it('lays out right-to-left, swaps the horizontal arrows and localises names (Persian, Saturday first)', async () => {
			// Farsi stays LTR on "Match language", so the RTL layout is the user's explicit choice here.
			useAppStore.setState({ layoutDirection: 'rtl' });
			await i18n.changeLanguage('fa');
			const { container } = render(<Calendar value={new Date(2026, 9, 28)} onSelect={() => {}} autoFocus />);
			expect(container.querySelector('[data-slot="calendar"]')).toHaveAttribute('dir', 'rtl');
			const heads = screen.getAllByRole('columnheader');
			expect(heads[0]).toHaveAttribute('aria-label', new Intl.DateTimeFormat('fa-u-ca-gregory', { weekday: 'long' }).format(new Date(2023, 0, 7)));
			const before = focused();
			fireEvent.keyDown(before, { key: 'ArrowLeft' });
			// Left is "next day" in RTL.
			const next = focused();
			expect(next).not.toBe(before);
			expect(next.getAttribute('aria-label')).toBe(
				new Intl.DateTimeFormat('fa-u-ca-gregory', { dateStyle: 'full' }).format(new Date(2026, 9, 29)),
			);
		}, 30_000);

		it('follows the forced layout direction, not the language', async () => {
			useAppStore.setState({ layoutDirection: 'ltr' });
			await i18n.changeLanguage('ar');
			const { container } = render(<Calendar value={new Date(2026, 9, 28)} onSelect={() => {}} />);
			expect(container.querySelector('[data-slot="calendar"]')).toHaveAttribute('dir', 'ltr');
		});
	});
});
