import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconLoader } from '@cove-suite/icons';

import { ConfirmModal } from '@/components/ConfirmModal';
import { ModalShell } from '@/components/modal-shell';
import { Badge, Button } from '@cove-suite/ui';
import { useAuthStore } from '@/store/store';
import { canInstallBots } from '../lib/roles';
import {
	useMarketplaceConfigure,
	useMarketplaceInstall,
	useMarketplaceUninstall,
	useMarketplaceUpdate,
} from '../api/use-marketplace';
import type { MarketplaceInstalled, MarketplaceItem } from '../types/marketplace.types';
import { adminErrorMessage } from '../utils/admin-errors';
import {
	buildConfig,
	configErrorDetails,
	initialDraft,
	localizedText,
	minVersionDetail,
	missingRequired,
	translationOf,
	type MarketplaceDraft,
} from '../utils/marketplace';
import { BotListedRow, BotListedToggle } from './bot-listed-switch';
import { MarketplaceConfigForm } from './marketplace-config-form';

interface Props {
	item: MarketplaceItem | null;
	/** The marketplace bots of this server, to find the config of an install. */
	installed: MarketplaceInstalled[];
	onClose: () => void;
}

/** One catalog bot: what it does, how it can be set up, and Install / Configure / Update / Remove. */
export function MarketplaceDetail({ item, installed, onClose }: Props) {
	if (!item) return null;
	// The first install of this entry is the one the buttons act on.
	const ref = item.installs[0];
	const mine = ref ? installed.find((i) => i.bot_id === ref.bot_id) : undefined;
	// A new form for another bot, and after the saved config or version changed (saving, updating).
	const formKey = [item.id, mine?.bot_id, mine?.version, JSON.stringify(mine?.config)].join('|');
	return <DetailBody key={formKey} item={item} mine={mine} updateAvailable={Boolean(ref?.update_available)} onClose={onClose} />;
}

interface BodyProps {
	item: MarketplaceItem;
	mine: MarketplaceInstalled | undefined;
	updateAvailable: boolean;
	onClose: () => void;
}

function DetailBody({ item, mine, updateAvailable, onClose }: BodyProps) {
	const { t, i18n } = useTranslation();
	// Moderators see the catalog and what is installed, but only admins and the owner change it.
	const canInstall = canInstallBots(useAuthStore((s) => s.user?.server_role));
	const install = useMarketplaceInstall();
	const configure = useMarketplaceConfigure();
	const update = useMarketplaceUpdate();
	const uninstall = useMarketplaceUninstall();
	const [confirmRemove, setConfirmRemove] = useState(false);
	const fields = mine ? mine.config_schema : item.config;
	const [draft, setDraft] = useState<MarketplaceDraft>(() => initialDraft(fields, mine?.config));
	const [error, setError] = useState<{ key: string; message: string } | undefined>();
	// Anyone on the server can find a new bot unless the admin switches that off here.
	const [listed, setListed] = useState(true);
	const translation = translationOf(item.translations, i18n.language);
	const text = localizedText(item, i18n.language);
	const busy = install.isPending || configure.isPending || update.isPending || uninstall.isPending;
	const needsServer = !item.compatible;

	const fail = (err: unknown) => {
		const d = configErrorDetails(err);
		if (d) {
			const message = t('admin.marketplace.reasons.' + d.reason, { defaultValue: t('admin.marketplace.reasons.invalid') });
			setError({ key: d.key, message });
			toast.error(t('admin.marketplace.config_invalid', { field: d.key, reason: message }));
			return;
		}
		const min = minVersionDetail(err);
		toast.error(min ? t('admin.errors.marketplace_server_too_old', { version: min }) : adminErrorMessage(t, err));
	};
	const check = (): boolean => {
		const miss = missingRequired(fields, draft);
		if (!miss) return true;
		const message = t('admin.marketplace.reasons.required');
		setError({ key: miss.key, message });
		return false;
	};

	const doInstall = async () => {
		if (!check()) return;
		setError(undefined);
		try {
			await install.mutateAsync({ id: item.id, config: buildConfig(fields, draft, 'install'), listed });
			toast.success(t('admin.marketplace.installed_toast', { name: text.name }));
		} catch (err) {
			fail(err);
		}
	};
	const doSave = async () => {
		if (!mine || !check()) return;
		setError(undefined);
		try {
			await configure.mutateAsync({ botId: mine.bot_id, config: buildConfig(fields, draft, 'configure') });
			toast.success(t('admin.marketplace.saved_toast'));
		} catch (err) {
			fail(err);
		}
	};
	const doUpdate = async () => {
		if (!mine) return;
		setError(undefined);
		try {
			await update.mutateAsync({ botId: mine.bot_id });
			toast.success(t('admin.marketplace.updated_toast', { version: item.version }));
		} catch (err) {
			fail(err);
		}
	};
	const doRemove = async () => {
		if (!mine) return;
		try {
			await uninstall.mutateAsync(mine.bot_id);
			toast.success(t('admin.marketplace.removed_toast', { name: text.name }));
			onClose();
		} catch (err) {
			fail(err);
		}
	};

	const footer = (
		<>
			{canInstall && mine && (
				<Button variant="ghost" className="me-auto text-destructive" disabled={busy} onClick={() => setConfirmRemove(true)}>
					{t('admin.marketplace.remove')}
				</Button>
			)}
			<Button variant="outline" onClick={onClose}>
				{t('common.close')}
			</Button>
			{!canInstall ? null : mine ? (
				<>
					{updateAvailable && (
						<Button disabled={busy || needsServer} onClick={doUpdate}>
							{update.isPending && <IconLoader className="animate-spin" />}
							{t('admin.marketplace.update_to', { version: mine.latest_version ?? item.version })}
						</Button>
					)}
					<Button variant={updateAvailable ? 'outline' : 'default'} disabled={busy} onClick={doSave}>
						{configure.isPending && <IconLoader className="animate-spin" />}
						{t('admin.marketplace.save')}
					</Button>
				</>
			) : (
				<Button disabled={busy || needsServer} onClick={doInstall}>
					{install.isPending && <IconLoader className="animate-spin" />}
					{t('admin.marketplace.install')}
				</Button>
			)}
		</>
	);

	return (
		<>
			<ModalShell open onOpenChange={(o) => !o && onClose()} title={text.name} description={text.short} size="lg" footer={footer}>
				<div className="space-y-5 p-6">
					<div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
						<Badge variant="secondary">{t(`admin.marketplace.categories.${item.category}`, { defaultValue: item.category })}</Badge>
						<span>{t('admin.marketplace.version', { version: item.version })}</span>
						<span>{t('admin.marketplace.by', { author: item.author })}</span>
						{mine && <Badge>{t('admin.marketplace.installed_as', { username: mine.username })}</Badge>}
						{updateAvailable && <Badge variant="outline">{t('admin.marketplace.update_available')}</Badge>}
					</div>
					{!canInstall && <p className="text-xs text-muted-foreground">{t('admin.bot_packages.blocked.admin_required')}</p>}
					{needsServer && (
						<p role="alert" className="rounded-lg bg-secondary px-3 py-2 text-sm text-foreground">
							{t('admin.marketplace.needs_newer_server', { version: item.min_server_version })}
						</p>
					)}
					<p className="whitespace-pre-line text-sm leading-relaxed text-foreground">{text.long}</p>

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

					<section className="space-y-3">
						<h3 className="text-sm font-semibold text-foreground">{t('admin.marketplace.settings')}</h3>
						<MarketplaceConfigForm
							fields={fields}
							translation={translation}
							draft={draft}
							disabled={busy || !canInstall}
							error={error}
							onChange={(k, v) => {
								setDraft((d) => ({ ...d, [k]: v }));
								if (error?.key === k) setError(undefined);
							}}
						/>
					</section>
					{mine ? (
						<BotListedToggle botId={mine.bot_id} listed={mine.listed} canChange={canInstall} />
					) : (
						canInstall && <BotListedRow checked={listed} onCheckedChange={setListed} disabled={busy} />
					)}
					{canInstall && <p className="text-xs text-muted-foreground">{mine ? t('admin.marketplace.add_to_chat_hint') : t('admin.marketplace.after_install_hint')}</p>}
				</div>
			</ModalShell>
			<ConfirmModal
				isOpen={confirmRemove}
				onClose={() => setConfirmRemove(false)}
				onConfirm={doRemove}
				title={t('admin.marketplace.remove_title', { name: text.name })}
				message={t('admin.marketplace.remove_message')}
				confirmText={t('admin.marketplace.remove')}
				variant="danger"
			/>
		</>
	);
}
