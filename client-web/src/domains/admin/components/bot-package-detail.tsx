import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconLoader } from '@cove-suite/icons';

import { ConfirmModal } from '@/components/ConfirmModal';
import { ModalShell } from '@/components/modal-shell';
import { Button, Progress } from '@cove-suite/ui';
import { useBotPackageLogs, useBotPackagePatch, useBotPackageUninstall } from '../api/use-bot-packages';
import type { BotPackageItem, BotPackagePolicy } from '../types/bot-packages.types';
import {
	buildPackageConfig,
	currentValues,
	firstMissing,
	formatBytes,
	memoryMB,
	packageErrorMessage,
	secretState,
	storagePercent,
} from '../utils/bot-packages';
import { initialDraft, type MarketplaceDraft } from '../utils/marketplace';
import { BotListedToggle } from './bot-listed-switch';
import { BotPackagePermissions } from './bot-package-permissions';
import { BotPackageUpload } from './bot-package-upload';
import { MarketplaceConfigForm } from './marketplace-config-form';
import { StepUpDialog } from './step-up-dialog';

interface Props {
	item: BotPackageItem | null;
	policy: BotPackagePolicy;
	/** The caller is an admin or the owner. A moderator only views the bot and can switch it off. */
	canInstall: boolean;
	onClose: () => void;
}

/** One uploaded bot: status, what it may do, how much it uses, its settings and log, and the actions on it. */
export function BotPackageDetail({ item, policy, canInstall, onClose }: Props) {
	if (!item) return null;
	// A fresh form after the saved settings or the version changed.
	const key = [item.bot_id, item.version, item.updated_at].join('|');
	return <Body key={key} item={item} policy={policy} canInstall={canInstall} onClose={onClose} />;
}

function Stat({ label, value }: { label: string; value: string }) {
	return (
		<div className="rounded-lg bg-secondary px-3 py-2">
			<div className="text-xs text-muted-foreground">{label}</div>
			<div className="text-sm font-medium text-foreground">{value}</div>
		</div>
	);
}

function Body({ item, policy, canInstall, onClose }: Required<Omit<Props, 'item'>> & { item: BotPackageItem }) {
	const { t, i18n } = useTranslation();
	const patch = useBotPackagePatch();
	const uninstall = useBotPackageUninstall();
	const [draft, setDraft] = useState<MarketplaceDraft>(() => initialDraft(item.settings, currentValues(item.settings)));
	const [formError, setFormError] = useState<{ key: string; message: string } | undefined>();
	const [confirmRemove, setConfirmRemove] = useState(false);
	const [updating, setUpdating] = useState(false);
	const [password, setPassword] = useState<null | { enabled?: boolean; save?: boolean }>(null);
	const canChange = canInstall;
	// A moderator may only switch a running bot off.
	const canSwitchOff = canInstall || item.enabled;
	const busy = patch.isPending || uninstall.isPending;
	const when = (iso?: string) => (iso ? new Date(iso).toLocaleString(i18n.language) : t('admin.bot_packages.never'));

	const apply = async (body: { enabled?: boolean; save?: boolean }, pw: string) => {
		const settings = body.save ? buildPackageConfig(item.settings, draft, 'configure') : undefined;
		await patch.mutateAsync({ botId: item.bot_id, enabled: body.enabled, settings, password: pw || undefined });
		toast.success(t(body.save ? 'admin.bot_packages.saved_toast' : body.enabled ? 'admin.bot_packages.enabled_toast' : 'admin.bot_packages.disabled_toast'));
	};
	// Changing code asks for the password again; rules do not. Switching off never does.
	const act = async (body: { enabled?: boolean; save?: boolean }) => {
		if (body.save) {
			const miss = firstMissing(item.settings, draft);
			if (miss) {
				setFormError({ key: miss.key, message: t('admin.marketplace.reasons.required') });
				return;
			}
			setFormError(undefined);
		}
		const needsPassword = item.has_code && (body.save || body.enabled === true);
		if (needsPassword) {
			setPassword(body);
			return;
		}
		try {
			await apply(body, '');
		} catch (err) {
			toast.error(packageErrorMessage(t, err));
		}
	};
	const remove = async () => {
		try {
			await uninstall.mutateAsync(item.bot_id);
			toast.success(t('admin.bot_packages.removed_toast', { name: item.name }));
			onClose();
		} catch (err) {
			toast.error(packageErrorMessage(t, err));
		}
	};

	const footer = (
		<>
			{canChange && (
				<Button variant="ghost" className="me-auto text-destructive" disabled={busy} onClick={() => setConfirmRemove(true)}>
					{t('admin.bot_packages.remove')}
				</Button>
			)}
			<Button variant="outline" onClick={onClose}>
				{t('common.close')}
			</Button>
			{canChange && (
				<Button variant="outline" disabled={busy || !policy.enabled} onClick={() => setUpdating(true)}>
					{t('admin.bot_packages.update')}
				</Button>
			)}
			{canSwitchOff && (
				<Button variant="outline" disabled={busy} onClick={() => act({ enabled: !item.enabled })}>
					{patch.isPending && <IconLoader className="animate-spin" />}
					{t(item.enabled ? 'admin.bot_packages.switch_off' : 'admin.bot_packages.switch_on')}
				</Button>
			)}
		</>
	);

	return (
		<>
			<ModalShell open onOpenChange={(o) => !o && onClose()} title={item.name} description={item.description} size="lg" footer={footer}>
				<div className="space-y-5 p-6">
					<div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
						<span>{t('admin.marketplace.version', { version: item.version })}</span>
						<span>{t('admin.marketplace.by', { author: item.author })}</span>
						<span>{t(`admin.bot_packages.kind.${item.kind}`)}</span>
						<span dir="ltr">@{item.username}</span>
						{item.has_code && <span>{t(item.signed ? 'admin.bot_packages.signed_short' : 'admin.bot_packages.unsigned_short')}</span>}
					</div>

					<p
						role="status"
						className={`rounded-lg px-3 py-2 text-sm ${item.enabled ? 'bg-secondary text-foreground' : 'bg-secondary text-foreground'}`}
					>
						{item.enabled
							? t('admin.bot_packages.status_on')
							: item.disabled_reason
								? t(`admin.bot_packages.status_off_${item.disabled_reason}`, { defaultValue: t('admin.bot_packages.status_off') })
								: t('admin.bot_packages.status_off')}
					</p>
					{!canInstall && <p className="text-xs text-muted-foreground">{t('admin.bot_packages.blocked.admin_required')}</p>}

					<BotListedToggle botId={item.bot_id} listed={item.listed} canChange={canInstall} />

					{item.has_code && (
						<section className="space-y-2">
							<h3 className="text-sm font-semibold text-foreground">{t('admin.bot_packages.usage')}</h3>
							<div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
								<Stat label={t('admin.bot_packages.calls')} value={String(item.usage.calls)} />
								<Stat label={t('admin.bot_packages.errors')} value={String(item.usage.errors + item.usage.timeouts)} />
								<Stat label={t('admin.bot_packages.cpu')} value={t('admin.bot_packages.seconds', { n: (item.usage.cpu_ms / 1000).toFixed(1) })} />
								<Stat label={t('admin.bot_packages.memory')} value={`${memoryMB(item.usage)} / ${item.limits.memory_mb} MB`} />
							</div>
							<div className="space-y-1">
								<div className="flex justify-between text-xs text-muted-foreground">
									<span>{t('admin.bot_packages.storage')}</span>
									<span dir="ltr">
										{formatBytes(item.usage.storage_bytes)} / {formatBytes(item.storage_limit_bytes)}
									</span>
								</div>
								<Progress value={storagePercent(item.usage, item.storage_limit_bytes)} aria-label={t('admin.bot_packages.storage')} />
							</div>
							<p className="text-xs text-muted-foreground">
								{t('admin.bot_packages.last_call', { when: when(item.usage.last_call_at) })}
								{item.usage.last_error ? ` - ${t('admin.bot_packages.last_error', { message: item.usage.last_error })}` : ''}
							</p>
						</section>
					)}

					<section className="space-y-2">
						<h3 className="text-sm font-semibold text-foreground">{t('admin.bot_packages.permissions')}</h3>
						<BotPackagePermissions permissions={item.permissions} />
					</section>

					{item.commands.length > 0 && (
						<section className="space-y-1">
							<h3 className="text-sm font-semibold text-foreground">{t('admin.marketplace.commands')}</h3>
							<ul className="space-y-0.5 text-sm text-muted-foreground">
								{item.commands.map((c) => (
									<li key={c.name}>
										<span dir="ltr" className="font-mono text-foreground">/{c.name}</span>
										{c.description ? ` - ${c.description}` : ''}
									</li>
								))}
							</ul>
						</section>
					)}

					{item.settings.length > 0 && (
						<section className="space-y-3">
							<h3 className="text-sm font-semibold text-foreground">{t('admin.marketplace.settings')}</h3>
							<MarketplaceConfigForm
								fields={item.settings}
								draft={draft}
								disabled={busy || !canChange}
								error={formError}
								secrets={secretState(item.settings)}
								onChange={(k, v) => {
									setDraft((d) => ({ ...d, [k]: v }));
									if (formError?.key === k) setFormError(undefined);
								}}
							/>
							{canChange && (
								<Button size="sm" disabled={busy} onClick={() => act({ save: true })}>
									{t('admin.marketplace.save')}
								</Button>
							)}
						</section>
					)}

					{item.has_code && <LogList botId={item.bot_id} />}
					<p className="text-xs text-muted-foreground">{t('admin.bot_packages.add_to_chat_hint')}</p>
				</div>
			</ModalShell>

			{canChange && <BotPackageUpload
				open={updating}
				onClose={() => setUpdating(false)}
				policy={policy}
				updateBotId={item.bot_id}
				updatePackageId={item.package_id}
			/>}
			<ConfirmModal
				isOpen={confirmRemove}
				onClose={() => setConfirmRemove(false)}
				onConfirm={remove}
				title={t('admin.bot_packages.remove_title', { name: item.name })}
				message={t('admin.bot_packages.remove_message')}
				confirmText={t('admin.bot_packages.remove')}
				variant="danger"
			/>
			{password && (
				<StepUpDialog
					open
					onOpenChange={(o) => !o && setPassword(null)}
					title={t('admin.bot_packages.confirm_code_title')}
					description={t('admin.bot_packages.confirm_code_description')}
					confirmLabel={t('common.confirm')}
					onSubmit={async ({ password: pw }) => {
						await apply(password, pw);
					}}
				/>
			)}
		</>
	);
}

function LogList({ botId }: { botId: string }) {
	const { t, i18n } = useTranslation();
	const logs = useBotPackageLogs(botId);
	const items = logs.data?.items ?? [];
	return (
		<section className="space-y-2">
			<h3 className="text-sm font-semibold text-foreground">{t('admin.bot_packages.log')}</h3>
			{items.length === 0 ? (
				<p className="text-sm text-muted-foreground">{t('admin.bot_packages.log_empty')}</p>
			) : (
				<ul dir="ltr" className="max-h-48 space-y-0.5 overflow-y-auto rounded-lg bg-secondary p-3 font-mono text-xs text-foreground">
					{items.map((l, i) => (
						<li key={`${l.at}-${i}`} className="break-words">
							<span className="text-muted-foreground">{new Date(l.at).toLocaleTimeString(i18n.language)}</span> [{l.level}] {l.message}
						</li>
					))}
				</ul>
			)}
		</section>
	);
}
