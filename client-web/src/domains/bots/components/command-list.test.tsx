import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { CommandList } from './command-list';

const LONG =
	'Instructor: customize Professor Twin for this channel (name=... | course=... | prompt=...) ' +
	'and then keep going with a description that is much longer than any row could show on one line, ' +
	'https://example.com/a/very/long/path/without/spaces/that/would/otherwise/push/the/row/wider/than/its/box';

describe('CommandList', () => {
	it('shows the command name on its own line, left to right, and wraps the description', () => {
		render(<CommandList commands={[{ name: 'set_persona', description: LONG }, { name: 'guide' }]} testId="list" />);
		const name = screen.getByText('/set_persona');
		expect(name.getAttribute('dir')).toBe('ltr');
		expect(name.className).toContain('block');
		const text = screen.getByText(LONG);
		expect(text.className).toContain('break-words');
		expect(text.className).toContain('whitespace-normal');
		expect(text.className).not.toContain('truncate');
		expect(screen.getByTestId('list').className).toContain('min-w-0');
	});

	it('leaves out the description line when a command has none', () => {
		const { container } = render(<CommandList commands={[{ name: 'guide' }]} />);
		expect(container.querySelectorAll('li > span')).toHaveLength(1);
	});
});
