import { describe, expect, it, vi } from 'vitest';
import { render } from '@testing-library/react';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';
import { AdminTab } from './admin-tab';

// The tab list asks the server which optional features exist (uploaded bots); nothing here needs a server.
vi.mock('@/domains/system/api/use-server-capabilities', () => ({
	useServerCapabilities: () => ({ capabilities: [], isLoaded: true, supports: () => false }),
}));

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
