import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';

vi.mock('react-i18next', async (importOriginal) => ({
	...(await importOriginal<typeof import('react-i18next')>()),
	useTranslation: () => ({ t: (k: string) => k, i18n: { language: 'en' } }),
}));
vi.mock('@/domains/bots/hooks/use-bots', () => ({ useBotsSupported: () => true }));

import { Sidebar } from './Sidebar';

const show = (server_role?: string) => {
	useAuthStore.setState({ user: { id: 'u', username: 'u', server_role } as AuthUser, incomingRequests: [] });
	render(<Sidebar activeTab="account" setActiveTab={() => {}} />);
};

describe('Settings sidebar admin entry', () => {
	for (const role of ['owner', 'admin', 'moderator']) {
		it(`shows the admin panel to a ${role}`, () => {
			show(role);
			expect(screen.getByText('admin.title')).toBeInTheDocument();
		});
	}

	for (const role of [undefined, '', 'superuser']) {
		it(`hides it for ${JSON.stringify(role)}`, () => {
			show(role);
			expect(screen.queryByText('admin.title')).not.toBeInTheDocument();
		});
	}
});
