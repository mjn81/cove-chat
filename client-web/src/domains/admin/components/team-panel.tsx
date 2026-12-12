import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconShieldCheck, IconTrash } from '@cove-suite/icons';

import { Badge, Button, Input, FormField, NativeSelect } from '@cove-suite/ui';
import { useAuthStore } from '@/store/store';
import {
	useAdminAccounts,
	useGrantAdmin,
	useRevokeAdmin,
	useTransferOwner,
} from '../api/use-admin';
import { assignableRoles, canManageRole, isOwnerRole, type ServerRole } from '../lib/roles';
import { StepUpDialog } from './step-up-dialog';

type Assignable = Exclude<ServerRole, 'owner'>;

type Pending =
	| { kind: 'set'; username: string; role: Assignable }
	| { kind: 'revoke'; username: string }
	| { kind: 'transfer'; username: string };

/**
 * The server team: who can open the admin panel and with which role. Everyone on the team sees the list. The owner can
 * make admins and moderators; an admin can only make and remove moderators. Every change asks for the password again,
 * and the server checks the rules independently.
 */
export function TeamPanel() {
	const { t } = useTranslation();
	const me = useAuthStore((s) => s.user);
	const viewer = me?.server_role;
	const isOwner = isOwnerRole(viewer);
	const options = assignableRoles(viewer) as Assignable[];
	const accounts = useAdminAccounts();
	const grant = useGrantAdmin();
	const revoke = useRevokeAdmin();
	const transfer = useTransferOwner();
	const [username, setUsername] = useState('');
	const [newRole, setNewRole] = useState<Assignable>('moderator');
	const [pending, setPending] = useState<Pending | null>(null);
	const addRole = options.includes(newRole) ? newRole : options[0];

	const submit = async (password: string) => {
		if (!pending) return;
		const { username: name } = pending;
		if (pending.kind === 'set') await grant.mutateAsync({ username: name, password, role: pending.role });
		else if (pending.kind === 'revoke') await revoke.mutateAsync({ username: name, password });
		else await transfer.mutateAsync({ username: name, password, confirm: 'TRANSFER' });
		toast.success(t(pending.kind === 'set' ? `admin.team.done_set_${pending.role}` : `admin.team.done_${pending.kind}`, { username: name }));
		if (pending.kind === 'set') setUsername('');
	};

	const confirmKey = pending ? (pending.kind === 'set' ? `set_${pending.role}` : pending.kind) : '';

	return (
		<div className="space-y-6">
			<p className="text-sm text-muted-foreground">{t('admin.team.description')}</p>

			<ul className="divide-y divide-border/60 overflow-hidden rounded-xl bg-card">
				{accounts.data?.admins.map((a) => {
					// The roles this person could be switched to; with none, the role is shown as a label.
					const choices = options.filter((r) => r !== a.role && canManageRole(viewer, a.role, r));
					const canRemove = canManageRole(viewer, a.role, undefined);
					return (
						<li key={a.id} className="flex items-center gap-3 px-4 py-3">
							<IconShieldCheck size={16} className="text-muted-foreground" />
							<span className="font-medium text-foreground">{a.username}</span>
							{choices.length === 0 && (
								<Badge variant={a.role === 'owner' ? 'default' : 'secondary'}>{t(`admin.roles.${a.role}`)}</Badge>
							)}
							<div className="ms-auto flex items-center gap-1">
								{choices.length > 0 && (
									<NativeSelect
										wrapperClassName="w-36"
										aria-label={t('admin.team.role_of', { username: a.username })}
										value={a.role}
										onChange={(e) => {
											const role = e.target.value as Assignable;
											if (role !== a.role) setPending({ kind: 'set', username: a.username, role });
										}}
									>
										{[a.role, ...choices].map((r) => (
											<option key={r} value={r}>
												{t(`admin.roles.${r}`)}
											</option>
										))}
									</NativeSelect>
								)}
								{isOwner && a.role === 'admin' && (
									<Button
										size="sm"
										variant="outline"
										onClick={() => setPending({ kind: 'transfer', username: a.username })}
									>
										{t('admin.team.make_owner')}
									</Button>
								)}
								{canRemove && (
									<Button
										size="icon"
										variant="ghost"
										aria-label={t('admin.team.remove', { username: a.username })}
										onClick={() => setPending({ kind: 'revoke', username: a.username })}
									>
										<IconTrash className="text-destructive" />
									</Button>
								)}
							</div>
						</li>
					);
				})}
			</ul>

			{options.length > 0 && (
				<form
					className="flex items-end gap-2"
					onSubmit={(e) => {
						e.preventDefault();
						if (username.trim()) setPending({ kind: 'set', username: username.trim(), role: addRole });
					}}
				>
					<FormField label={t('admin.team.add')} className="flex-1">
						{(c) => (
							<Input
								{...c}
								value={username}
								onChange={(e) => setUsername(e.target.value)}
								placeholder={t('admin.team.username_placeholder')}
								autoComplete="off"
								autoCorrect="off"
								autoCapitalize="off"
								spellCheck={false}
							/>
						)}
					</FormField>
					<FormField label={t('admin.team.role')} className="w-40">
						{(c) => (
							<NativeSelect {...c} value={addRole} onChange={(e) => setNewRole(e.target.value as Assignable)}>
								{options.map((r) => (
									<option key={r} value={r}>
										{t(`admin.roles.${r}`)}
									</option>
								))}
							</NativeSelect>
						)}
					</FormField>
					<Button type="submit" disabled={!username.trim()}>
						{t('admin.team.grant')}
					</Button>
				</form>
			)}

			<StepUpDialog
				open={pending !== null}
				onOpenChange={(o) => !o && setPending(null)}
				title={pending ? t(`admin.team.confirm_${confirmKey}_title`, { username: pending.username }) : ''}
				description={pending ? t(`admin.team.confirm_${confirmKey}_description`, { username: pending.username }) : ''}
				confirmLabel={t('common.confirm')}
				destructive={pending?.kind === 'revoke' || pending?.kind === 'transfer'}
				phrase={pending?.kind === 'transfer' ? 'TRANSFER' : undefined}
				onSubmit={({ password }) => submit(password)}
			/>
		</div>
	);
}
