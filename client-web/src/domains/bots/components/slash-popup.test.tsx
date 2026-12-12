import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }));

import type { ChannelCommand } from '../types/bots.types';
import { SlashPopup } from './slash-popup';

const LONG = 'Instructor: customize Professor Twin for this channel (name=... | course=... | prompt=...)';
const commands: ChannelCommand[] = [
	{
		bot_id: 'b1',
		bot_username: 'prof_twin',
		name: 'set_persona',
		description: LONG,
		options: [{ name: 'args', description: 'key=value pairs', type: 'string', required: true }],
	},
	{ bot_id: 'b1', bot_username: 'prof_twin', name: 'guide', description: 'Show the guide' },
];

describe('SlashPopup', () => {
	it('keeps the name and options on one line and cuts a long description after two lines', () => {
		render(<SlashPopup items={commands} selectedIndex={0} onHover={() => undefined} onPick={() => undefined} />);
		const usage = screen.getByText('/set_persona <args>');
		expect(usage.getAttribute('dir')).toBe('ltr');
		expect(usage.className).toContain('truncate');
		const desc = screen.getAllByTestId('slash-description')[0];
		expect(desc.className).toContain('line-clamp-2');
		expect(desc.className).toContain('break-words');
		expect(desc.getAttribute('dir')).toBe('auto');
		expect(desc.textContent).toContain(LONG);
	});

	it('has the full text as the tooltip of the row', () => {
		render(<SlashPopup items={commands} selectedIndex={0} onHover={() => undefined} onPick={() => undefined} />);
		const row = screen.getAllByRole('option')[0];
		expect(row.getAttribute('title')).toContain(LONG);
		expect(row.getAttribute('title')).toContain('/set_persona <args>');
	});

	it('picks and hovers rows', () => {
		const onPick = vi.fn();
		const onHover = vi.fn();
		render(<SlashPopup items={commands} selectedIndex={0} onHover={onHover} onPick={onPick} />);
		const row = screen.getAllByRole('option')[1];
		fireEvent.mouseEnter(row);
		fireEvent.click(row);
		expect(onHover).toHaveBeenCalledWith(1);
		expect(onPick).toHaveBeenCalledWith(commands[1]);
	});
});
