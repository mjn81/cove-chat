import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({ t: (k: string, o?: Record<string, unknown>) => (o ? `${k}:${Object.values(o).join('|')}` : k) }),
}));
vi.mock('@/domains/emoji/components/emoji', () => ({ EmojiText: ({ text }: { text: string }) => <>{text}</> }));

import { ReactionChips } from './reaction-chips';

const reactions = [
	{ emoji: '👍', count: 12, me: true, user_ids: ['me'] },
	{ emoji: '🔥', count: 1, me: false, user_ids: ['u2'] },
];

describe('ReactionChips', () => {
	it('draws one pill per emoji with its count and highlights mine', () => {
		render(<ReactionChips reactions={reactions} names={{ me: 'Me', u2: 'Alice' }} onToggle={() => {}} />);
		const buttons = screen.getAllByRole('button');
		expect(buttons).toHaveLength(2);
		expect(buttons[0]).toHaveAttribute('aria-pressed', 'true');
		expect(buttons[0]).toHaveAttribute('data-mine', 'true');
		expect(buttons[0]).toHaveTextContent('👍12');
		expect(buttons[1]).toHaveAttribute('aria-pressed', 'false');
	});

	it('is a rounded pill with room around it, wrapping rather than overflowing', () => {
		render(<ReactionChips reactions={reactions} names={undefined} onToggle={() => {}} />);
		const [pill] = screen.getAllByRole('button');
		expect(pill.className).toContain('rounded-full');
		expect(pill.className).toContain('h-7');
		expect(pill.className).toContain('tabular-nums');
		expect(screen.getByRole('group').className).toContain('flex-wrap');
		expect(screen.getByRole('group').className).toContain('gap-1.5');
	});

	it('toggles on click and labels the pill for screen readers', () => {
		const onToggle = vi.fn();
		render(<ReactionChips reactions={reactions} names={undefined} onToggle={onToggle} />);
		const pill = screen.getByRole('button', { name: 'chat.reactions.chip_label:👍|12' });
		fireEvent.click(pill);
		expect(onToggle).toHaveBeenCalledWith('👍');
	});
});
