import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o ? `${k}:${Object.values(o).join('|')}` : k),
	}),
}));
vi.mock('@/components/Avatar', () => ({ Avatar: ({ userId }: { userId: string }) => <i data-testid="avatar">{userId}</i> }));
vi.mock('@/domains/emoji/components/emoji', () => ({ Emoji: ({ char }: { char: string }) => <>{char}</> }));

import { MessageContextMenu, type MessageMenuSeen } from './message-context-menu';

const nameOf = (id: string) => ({ a: 'Alice', b: 'Bob', c: 'Carol', d: 'Dan', e: 'Eve' })[id] ?? id;
const reader = (userId: string, at = Date.now()) => ({ userId, at });
const actions = [{ id: 'reply', label: 'Reply', icon: null, onSelect: vi.fn() }];

function open(seen?: MessageMenuSeen) {
	render(
		<MessageContextMenu actions={actions} seen={seen}>
			<div data-testid="row">hello</div>
		</MessageContextMenu>,
	);
	fireEvent.contextMenu(screen.getByTestId('row'), { clientX: 5, clientY: 5 });
}

const group = (ids: string[]): MessageMenuSeen => ({ info: { seenBy: ids.map((i) => reader(i)) }, dm: false, nameOf });

describe('MessageContextMenu seen row', () => {
	it('names the readers of an own message in a group, above the actions', () => {
		open(group(['a', 'b']));
		const row = screen.getByTestId('menu-seen');
		expect(row.textContent).toMatch(/seen\.seen_by_names.*Alice.*, .*Bob/);
		expect(row.compareDocumentPosition(screen.getByTestId('menu-reply')) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('falls back to a count for many readers and stacks at most three avatars', () => {
		open(group(['a', 'b', 'c', 'd', 'e']));
		const row = screen.getByTestId('menu-seen');
		expect(row.textContent).toContain('seen.seen_by_count:5');
		expect(row.querySelectorAll('[data-testid="avatar"]')).toHaveLength(3);
	});

	it('lists every reader in a submenu', async () => {
		open(group(['a', 'b', 'c', 'd']));
		const row = screen.getByTestId('menu-seen');
		row.focus();
		fireEvent.keyDown(row, { key: 'ArrowRight' });
		const readers = await screen.findAllByTestId('menu-seen-reader');
		expect(readers).toHaveLength(4);
		expect(readers[0].textContent).toContain('Alice');
		expect(readers[0].textContent).toContain('seen.when_');
	});

	it('says "Not seen yet" when nobody has read it', () => {
		open({ info: { seenBy: [] }, dm: false, nameOf });
		expect(screen.getByTestId('menu-seen').textContent).toBe('seen.not_seen_yet');
	});

	it('shows one muted line with the time in a direct message', () => {
		open({ info: { seenBy: [reader('a')] }, dm: true, nameOf });
		expect(screen.getByTestId('menu-seen').textContent).toContain('seen.seen_at');
		expect(screen.queryByTestId('menu-seen-list')).toBeNull();
	});

	it('shows nothing when there are no receipts (others messages, channels, large groups)', () => {
		open(undefined);
		expect(screen.getByTestId('menu-reply')).toBeTruthy();
		expect(screen.queryByTestId('menu-seen')).toBeNull();
	});
});
