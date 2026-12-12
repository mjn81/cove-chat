import { describe, expect, it, vi } from 'vitest';
import { render } from '@testing-library/react';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';
import { AdminTab } from './admin-tab';

// The tab list asks the server which optional features exist (uploaded bots); nothing here needs a server.
vi.mock('@/domains/system/api/use-server-capabilities', () => ({
	useServerCapabilities: () => ({ capabilities: [], isLoaded: true, supports: () => false }),
}));

// The panels have their own tests and need a server; this file only checks which tabs each role gets.
vi.mock('./overview-panel', () => ({ OverviewPanel: () => null }));
vi.mock('./registration-panel', () => ({ RegistrationPanel: () => null }));
vi.mock('./config-panel', () => ({ ConfigPanel: () => null }));
vi.mock('./emoji-stickers-panel', () => ({ EmojiStickersPanel: () => null }));
vi.mock('./federation-panel', () => ({ FederationPanel: () => null }));
vi.mock('./marketplace-panel', () => ({ MarketplacePanel: () => null }));
vi.mock('./bot-packages-panel', () => ({ BotPackagesPanel: () => null }));
vi.mock('./team-panel', () => ({ TeamPanel: () => null }));
vi.mock('./notice-panel', () => ({ NoticePanel: () => null }));
vi.mock('./data-panel', () => ({ DataPanel: () => null }));
vi.mock('@/domains/reports/components/admin-reports-panel', () => ({ AdminReportsPanel: () => null }));

describe('AdminTab', () => {
	it('renders nothing for an account without a server role', () => {
		useAuthStore.setState({ user: { id: 'u1', username: 'member' } as AuthUser });
		const { container } = render(<AdminTab />);
		expect(container).toBeEmptyDOMElement();
	});

	it('renders nothing when signed out', () => {
		useAuthStore.setState({ user: null });
		const { container } = render(<AdminTab />);
		expect(container).toBeEmptyDOMElement();
	});
});

describe('AdminTab by role', () => {
	const tabs = (role: string) => {
		useAuthStore.setState({ user: { id: 'u1', username: 'x', server_role: role } as AuthUser });
		const { container } = render(<AdminTab />);
		return container;
	};

	it('shows a moderator the panel with the Team tab but not the owner-only tabs', () => {
		const c = tabs('moderator');
		expect(c.textContent).toContain('Team');
		expect(c.textContent).not.toContain('Data');
		expect(c.textContent).not.toContain('Notices');
	});

	it('shows the owner-only tabs to the owner only', () => {
		expect(tabs('owner').textContent).toContain('Data');
	});

	it('renders nothing for an unknown role', () => {
		expect(tabs('superuser')).toBeEmptyDOMElement();
	});
});
