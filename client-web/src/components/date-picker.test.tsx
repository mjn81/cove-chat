import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import '@/i18n';
import { DatePicker } from './date-picker';

function Harness({ initial = '', min, max }: { initial?: string; min?: string; max?: string }) {
	const [v, setV] = useState(initial);
	return <DatePicker value={v} onChange={setV} min={min} max={max} aria-label="From" />;
}

describe('DatePicker', () => {
	it('shows the formatted date on the trigger and opens the calendar on the selected month', async () => {
		render(<Harness initial="2026-03-14" />);
		const trigger = screen.getByRole('button', { name: 'From' });
		expect(trigger).toHaveTextContent('Mar 14, 2026');
		fireEvent.click(trigger);
		expect(await screen.findByRole('grid', { name: 'March 2026' })).toBeInTheDocument();
	}, 30_000);

	it('picks a day, closes and returns focus to the trigger', async () => {
		render(<Harness initial="2026-03-14" />);
		const trigger = screen.getByRole('button', { name: 'From' });
		trigger.focus();
		fireEvent.click(trigger);
		fireEvent.click(await screen.findByRole('gridcell', { name: /March 20, 2026/ }));
		await waitFor(() => expect(screen.queryByRole('grid')).not.toBeInTheDocument());
		expect(trigger).toHaveTextContent('Mar 20, 2026');
		await waitFor(() => expect(document.activeElement).toBe(trigger));
	}, 30_000);

	it('Escape closes and returns focus to the trigger', async () => {
		render(<Harness initial="2026-03-14" />);
		const trigger = screen.getByRole('button', { name: 'From' });
		trigger.focus();
		fireEvent.click(trigger);
		await screen.findByRole('grid');
		fireEvent.keyDown(document.activeElement ?? document.body, { key: 'Escape' });
		await waitFor(() => expect(screen.queryByRole('grid')).not.toBeInTheDocument());
		await waitFor(() => expect(document.activeElement).toBe(trigger));
	}, 30_000);

	it('disables days outside min/max and clears an optional value', async () => {
		render(<Harness initial="2026-03-14" min="2026-03-10" max="2026-03-20" />);
		fireEvent.click(screen.getByRole('button', { name: 'From' }));
		expect(await screen.findByRole('gridcell', { name: /March 9, 2026/ })).toBeDisabled();
		expect(screen.getByRole('gridcell', { name: /March 21, 2026/ })).toBeDisabled();
		fireEvent.keyDown(document.activeElement ?? document.body, { key: 'Escape' });
		await waitFor(() => expect(screen.queryByRole('grid')).not.toBeInTheDocument());
		fireEvent.click(screen.getByRole('button', { name: 'Clear' }));
		expect(screen.getByRole('button', { name: 'From' })).toHaveTextContent('Pick a date');
	}, 30_000);
});
