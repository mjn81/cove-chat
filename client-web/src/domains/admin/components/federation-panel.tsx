import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Loader2 } from 'lucide-react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ConfirmModal } from '@/components/ConfirmModal';
import { FormField } from '@/components/form-field';
import { useAuthStore } from '@/store/store';
import { useAddFederationPeer, useAdminFederation, useFederationPeerAction } from '../api/use-admin';
import type { FederationPeer, FederationPeerAction } from '../types/admin.types';
import { adminErrorMessage } from '../utils/admin-errors';
import { StepUpDialog } from './step-up-dialog';

/**
 * The servers this one talks to: their state and last contact, and pausing, removing and (owner only) resuming them or
 * accepting a changed key. Switching federation on and editing the allow and deny lists is in the Settings tab.
 */
export function FederationPanel() {
	const { t, i18n } = useTranslation();
	const isOwner = useAuthStore((s) => s.user?.server_role) === 'owner';
	const overview = useAdminFederation();
	const add = useAddFederationPeer();
	const act = useFederationPeerAction();
	const [domain, setDomain] = useState('');
	const [removing, setRemoving] = useState<FederationPeer | null>(null);
	const [stepUp, setStepUp] = useState<{ peer: FederationPeer; action: 'resume' | 'accept-key' } | null>(null);

	if (overview.isLoading) return <Loader2 className="animate-spin text-muted-foreground" />;
	if (!overview.data) return <p className="text-sm text-muted-foreground">{t('admin.federation.unavailable')}</p>;
	const data = overview.data;

	const fail = (err: unknown) => toast.error(adminErrorMessage(t, err));
	const run = (peer: FederationPeer, action: FederationPeerAction) =>
		act.mutateAsync({ domain: peer.domain, action }).catch(fail);
	const when = (iso?: string) =>
		iso ? new Date(iso).toLocaleString(i18n.language) : t('admin.federation.never');

	return (
		<div className="space-y-6">
			<p className="text-sm text-muted-foreground">
				{t(data.enabled ? 'admin.federation.description' : 'admin.federation.disabled')}
			</p>

			<dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 rounded-lg border border-border bg-card px-4 py-3 text-sm">
				<dt className="text-muted-foreground">{t('admin.federation.domain')}</dt>
				<dd dir="ltr" className="truncate text-foreground">{data.domain || '-'}</dd>
				<dt className="text-muted-foreground">{t('admin.federation.mode')}</dt>
				<dd className="text-foreground">{t(`admin.federation.modes.${data.mode || 'allowlist'}`)}</dd>
				{data.key_id && (
					<>
						<dt className="text-muted-foreground">{t('admin.federation.key')}</dt>
						<dd dir="ltr" className="truncate font-mono text-xs text-foreground">{data.key_id}</dd>
					</>
				)}
			</dl>

			{data.peers.length === 0 ? (
				<p className="text-sm text-muted-foreground">{t('admin.federation.no_peers')}</p>
			) : (
				<ul className="divide-y divide-border rounded-lg border border-border bg-card">
					{data.peers.map((p) => (
						<li key={p.domain} className="space-y-2 px-4 py-3">
							<div className="flex flex-wrap items-center gap-2">
								<span dir="ltr" className="font-medium text-foreground">{p.domain}</span>
								<Badge variant={p.status === 'active' ? 'secondary' : 'destructive'}>
									{t(`admin.federation.status.${p.status}`)}
								</Badge>
								<div className="ms-auto flex flex-wrap gap-1">
									{p.status === 'key_changed' && isOwner && (
										<Button size="sm" onClick={() => setStepUp({ peer: p, action: 'accept-key' })}>
											{t('admin.federation.accept_key')}
										</Button>
									)}
									{(p.status === 'paused' || p.status === 'removed') && isOwner && (
										<Button size="sm" variant="outline" onClick={() => setStepUp({ peer: p, action: 'resume' })}>
											{t('admin.federation.resume')}
										</Button>
									)}
									{p.status !== 'paused' && p.status !== 'removed' && (
										<Button size="sm" variant="outline" disabled={act.isPending} onClick={() => run(p, 'pause')}>
											{t('admin.federation.pause')}
										</Button>
									)}
									{p.status !== 'removed' && (
										<Button size="sm" variant="ghost" className="text-destructive" onClick={() => setRemoving(p)}>
											{t('admin.federation.remove')}
										</Button>
									)}
								</div>
							</div>
							<div className="space-y-0.5 text-xs text-muted-foreground">
								<p>
									{t('admin.federation.last_contact', { when: when(p.last_contact) })}
									{p.queued > 0 && ` · ${t('admin.federation.queued', { count: p.queued })}`}
									{p.version && ` · ${p.version}`}
								</p>
								{p.key_id && <p dir="ltr" className="font-mono">{p.key_id}</p>}
								{p.pending_key_id && (
									<p className="text-destructive">{t('admin.federation.new_key', { key: p.pending_key_id })}</p>
								)}
								{p.last_error && (
									<p className="break-words text-destructive">
										{t('admin.federation.last_error', { when: when(p.last_error_at) })} <span dir="ltr">{p.last_error}</span>
									</p>
								)}
							</div>
						</li>
					))}
				</ul>
			)}

			{data.enabled && (
				<form
					className="flex items-end gap-2"
					onSubmit={(e) => {
						e.preventDefault();
						const name = domain.trim().toLowerCase();
						if (!name) return;
						add
							.mutateAsync(name)
							.then(() => {
								setDomain('');
								toast.success(t('admin.federation.added', { domain: name }));
							})
							.catch(fail);
					}}
				>
					<FormField label={t('admin.federation.add')} className="flex-1">
						{(c) => (
							<Input
								{...c}
								dir="ltr"
								value={domain}
								onChange={(e) => setDomain(e.target.value)}
								placeholder="chat.example.org"
								autoComplete="off"
								autoCorrect="off"
								autoCapitalize="off"
								spellCheck={false}
							/>
						)}
					</FormField>
					<Button type="submit" disabled={!domain.trim() || add.isPending}>
						{add.isPending && <Loader2 className="animate-spin" />}
						{t('admin.federation.connect')}
					</Button>
				</form>
			)}

			<ConfirmModal
				isOpen={removing !== null}
				onClose={() => setRemoving(null)}
				onConfirm={() => removing && void run(removing, 'remove')}
				title={t('admin.federation.remove_title', { domain: removing?.domain ?? '' })}
				message={t('admin.federation.remove_message')}
				confirmText={t('admin.federation.remove')}
				variant="danger"
			/>

			<StepUpDialog
				open={stepUp !== null}
				onOpenChange={(o) => !o && setStepUp(null)}
				title={stepUp ? t(`admin.federation.confirm.${stepUp.action}_title`, { domain: stepUp.peer.domain }) : ''}
				description={
					stepUp
						? t(`admin.federation.confirm.${stepUp.action}_description`, { key: stepUp.peer.pending_key_id ?? '' })
						: ''
				}
				confirmLabel={t('common.confirm')}
				destructive={stepUp?.action === 'accept-key'}
				onSubmit={async ({ password }) => {
					if (!stepUp) return;
					await act.mutateAsync({
						domain: stepUp.peer.domain,
						action: stepUp.action,
						password,
						keyId: stepUp.peer.pending_key_id,
					});
				}}
			/>
		</div>
	);
}
