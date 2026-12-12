import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';
import type { ConfigSetting } from '../types/admin.types';

const settings: ConfigSetting[] = [
	{ key: 'bots.enabled', group: 'bots', type: 'bool', owner_only: false, restart_required: false, value: true },
	{ key: 'invites.enabled', group: 'invites', type: 'bool', owner_only: false, restart_required: false, value: true },
];

vi.mock('react-i18next', async (importOriginal) => ({
	...(await importOriginal<typeof import('react-i18next')>()),
	useTranslation: () => ({ t: (k: string, o?: { defaultValue?: string }) => o?.defaultValue || k, i18n: { language: 'en' } }),
}));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn(), info: vi.fn() } }));
vi.mock('../api/use-admin', () => ({
	useAdminConfig: () => ({ isLoading: false, data: { settings } }),
	useUpdateAdminConfig: () => ({ isPending: false, mutateAsync: vi.fn() }),
}));
vi.mock('./server-restart-control', () => ({ ServerRestartControl: () => null }));

import { ConfigPanel } from './config-panel';

const switches = () => screen.getAllByRole('switch') as HTMLButtonElement[];
const as = (server_role: string) => useAuthStore.setState({ user: { id: 'u', username: 'u', server_role } as AuthUser });

describe('ConfigPanel bot settings', () => {
	beforeEach(() => as('owner'));

	for (const role of ['owner', 'admin']) {
		it(`lets the ${role} change the bots group`, () => {
			as(role);
			render(<ConfigPanel />);
			expect(switches().every((s) => !s.disabled)).toBe(true);
		});
	}

	it('locks the bots group for a moderator but not the other groups', () => {
		as('moderator');
		render(<ConfigPanel />);
		const [bots, invites] = switches();
		expect(bots).toBeDisabled();
		expect(invites).toBeEnabled();
		expect(screen.getByText(/admin.config.admins_only/)).toBeInTheDocument();
	});
});
