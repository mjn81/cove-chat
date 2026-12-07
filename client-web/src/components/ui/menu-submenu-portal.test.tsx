import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuSub,
	DropdownMenuSubContent,
	DropdownMenuSubTrigger,
	DropdownMenuTrigger,
} from './dropdown-menu';

/** The mute durations live in a submenu of the chat context menu; inside the parent's box they were clipped. */
describe('submenus are portalled', () => {
	it('renders the submenu outside its parent menu (not clipped by the parent overflow)', () => {
		render(
			<DropdownMenu open>
				<DropdownMenuTrigger>open</DropdownMenuTrigger>
				<DropdownMenuContent data-testid="parent">
					<DropdownMenuSub open>
						<DropdownMenuSubTrigger>Mute</DropdownMenuSubTrigger>
						<DropdownMenuSubContent data-testid="sub">
							<DropdownMenuItem>For 1 hour</DropdownMenuItem>
						</DropdownMenuSubContent>
					</DropdownMenuSub>
				</DropdownMenuContent>
			</DropdownMenu>,
		);
		const parent = screen.getByTestId('parent');
		const sub = screen.getByTestId('sub');
		expect(parent.contains(sub)).toBe(false);
		expect(sub.closest('body')).not.toBeNull();
		expect(screen.getByText('For 1 hour')).toBeTruthy();
	});
});
