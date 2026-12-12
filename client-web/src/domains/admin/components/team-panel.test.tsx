import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';

const grant = vi.fn();
const revoke = vi.fn();
const transfer = vi.fn();
const team = [
	{ id: 'o', username: 'olga', role: 'owner' },
	{ id: 'a', username: 'adam', role: 'admin' },
	{ id: 'm', username: 'mona', role: 'moderator' },
];

vi.mock('react-i18next', async (importOriginal) => ({
	...(await importOriginal<typeof import('react-i18next')>()),
	useTranslation: () => ({ t: (k: string, o?: Record<string, unknown>) => (o?.username ? `${k}:${o.username}` : k), i18n: { language: 'en' } }),
}));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('../api/use-admin', () => ({
	useAdminAccounts: () => ({ data: { admins: team } }),
	useGrantAdmin: () => ({ mutateAsync: grant }),
	useRevokeAdmin: () => ({ mutateAsync: revoke }),
	useTransferOwner: () => ({ mutateAsync: transfer }),
}));
// The password step is covered by its own tests: here confirming just sends a fixed password.
vi.mock('./step-up-dialog', () => ({
	StepUpDialog: ({ open, title, onSubmit }: { open: boolean; title: string; onSubmit: (v: { password: string }) => Promise<void> }) =>
		open ? (
			<div>
				<p>{title}</p>
				<button onClick={() => void onSubmit({ password: 'pw' })}>confirm</button>
			</div>
		) : null,
}));

import { TeamPanel } from './team-panel';

const as = (server_role: string) => useAuthStore.setState({ user: { id: 'me', username: 'me', server_role } as AuthUser });

describe('TeamPanel', () => {
	beforeEach(() => {
		grant.mockReset().mockResolvedValue({});
		revoke.mockReset().mockResolvedValue({});
		transfer.mockReset().mockResolvedValue({});
	});

	it('lists everyone with a role label and nothing to change for a moderator', () => {
		as('moderator');
		render(<TeamPanel />);
		expect(screen.getByText('olga')).toBeInTheDocument();
		expect(screen.getByText('admin.roles.owner')).toBeInTheDocument();
		expect(screen.getByText('admin.roles.admin')).toBeInTheDocument();
		expect(screen.getByText('admin.roles.moderator')).toBeInTheDocument();
		expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
		expect(screen.queryByRole('button')).not.toBeInTheDocument();
		expect(screen.queryByPlaceholderText('admin.team.username_placeholder')).not.toBeInTheDocument();
	});

	it('lets the owner change an admin or a moderator, but not the owner', () => {
		as('owner');
		render(<TeamPanel />);
		expect(screen.getByLabelText('admin.team.role_of:adam')).toBeInTheDocument();
		expect(screen.getByLabelText('admin.team.role_of:mona')).toBeInTheDocument();
		expect(screen.queryByLabelText('admin.team.role_of:olga')).not.toBeInTheDocument();
		expect(screen.queryByLabelText('admin.team.remove:olga')).not.toBeInTheDocument();
		expect(screen.getByLabelText('admin.team.remove:adam')).toBeInTheDocument();
		expect(screen.getAllByText('admin.team.make_owner')).toHaveLength(1);
	});

	it('sends the new role with the password when the owner switches an admin to moderator', async () => {
		as('owner');
		render(<TeamPanel />);
		fireEvent.change(screen.getByLabelText('admin.team.role_of:adam'), { target: { value: 'moderator' } });
		expect(screen.getByText('admin.team.confirm_set_moderator_title:adam')).toBeInTheDocument();
		fireEvent.click(screen.getByText('confirm'));
		await waitFor(() => expect(grant).toHaveBeenCalledWith({ username: 'adam', password: 'pw', role: 'moderator' }));
	});

	it('adds a person with the chosen role', async () => {
		as('owner');
		render(<TeamPanel />);
		fireEvent.change(screen.getByPlaceholderText('admin.team.username_placeholder'), { target: { value: 'newbie' } });
		fireEvent.change(screen.getByLabelText('admin.team.role'), { target: { value: 'admin' } });
		fireEvent.click(screen.getByRole('button', { name: 'admin.team.grant' }));
		fireEvent.click(screen.getByText('confirm'));
		await waitFor(() => expect(grant).toHaveBeenCalledWith({ username: 'newbie', password: 'pw', role: 'admin' }));
	});

	it('removes a role with the password', async () => {
		as('owner');
		render(<TeamPanel />);
		fireEvent.click(screen.getByLabelText('admin.team.remove:mona'));
		fireEvent.click(screen.getByText('confirm'));
		await waitFor(() => expect(revoke).toHaveBeenCalledWith({ username: 'mona', password: 'pw' }));
	});

	it('lets an admin remove moderators and add moderators only', async () => {
		as('admin');
		render(<TeamPanel />);
		expect(screen.queryByLabelText('admin.team.role_of:adam')).not.toBeInTheDocument();
		expect(screen.queryByLabelText('admin.team.remove:adam')).not.toBeInTheDocument();
		expect(screen.queryByLabelText('admin.team.remove:olga')).not.toBeInTheDocument();
		expect(screen.queryByText('admin.team.make_owner')).not.toBeInTheDocument();
		expect(screen.getByLabelText('admin.team.remove:mona')).toBeInTheDocument();
		const role = screen.getByLabelText('admin.team.role') as HTMLSelectElement;
		expect([...role.options].map((o) => o.value)).toEqual(['moderator']);
		fireEvent.change(screen.getByPlaceholderText('admin.team.username_placeholder'), { target: { value: 'newbie' } });
		fireEvent.click(screen.getByRole('button', { name: 'admin.team.grant' }));
		fireEvent.click(screen.getByText('confirm'));
		await waitFor(() => expect(grant).toHaveBeenCalledWith({ username: 'newbie', password: 'pw', role: 'moderator' }));
	});
});
