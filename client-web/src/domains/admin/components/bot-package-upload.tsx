import { useEffect, useRef, useState, type DragEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconLoader, IconUpload } from '@cove-suite/icons';

import { ModalShell } from '@/components/modal-shell';
import { Button, Checkbox, FormField, Input } from '@cove-suite/ui';
import { getChannelDisplayName, useAuthStore, useChannelStore } from '@/store/store';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { useBotPackageInspect, useBotPackageInstall, useBotPackageUpdate } from '../api/use-bot-packages';
import type { BotPackageInspect, BotPackagePolicy } from '../types/bot-packages.types';
import {
	buildPackageConfig,
	diffIsEmpty,
	firstMissing,
	isPackageFile,
	packageErrorMessage,
	secretState,
} from '../utils/bot-packages';
import { configErrorDetails, initialDraft, type MarketplaceDraft } from '../utils/marketplace';
import { BotPackagePermissions } from './bot-package-permissions';
import { BotListedRow } from './bot-listed-switch';
import { MarketplaceConfigForm } from './marketplace-config-form';
import { StepUpDialog } from './step-up-dialog';

interface Props {
	open: boolean;
	onClose: () => void;
	policy: BotPackagePolicy;
	/** Updating this bot: the package must be a newer version of it. Without it a package of an installed bot is an update too. */
	updateBotId?: string;
	updatePackageId?: string;
}

/**
 * Upload a bot package: pick the file, review what it asks for, fill in its settings, choose the chats and install.
 * The server checks the whole package again on install; nothing here is trusted.
 */
export function BotPackageUpload({ open, onClose, policy, updateBotId, updatePackageId }: Props) {
	const { t } = useTranslation();
	const inspect = useBotPackageInspect();
	const [file, setFile] = useState<File | null>(null);
	const [info, setInfo] = useState<BotPackageInspect | null>(null);
	const [error, setError] = useState('');

	const reset = () => {
		setFile(null);
		setInfo(null);
		setError('');
		inspect.reset();
	};
	const close = () => {
		reset();
		onClose();
	};

	const pick = async (f: File) => {
		setError('');
		if (!isPackageFile(f)) {
			setError(t('admin.bot_packages.not_a_package'));
			return;
		}
		try {
			const result = await inspect.mutateAsync(f);
			if (updatePackageId && result.id !== updatePackageId) {
				setError(t('admin.errors.bot_package_other_bot'));
				return;
			}
			setFile(f);
			setInfo(result);
		} catch (err) {
			setError(packageErrorMessage(t, err));
		}
	};

	return (
		<ModalShell
			open={open}
			onOpenChange={(o) => !o && close()}
			title={t(updateBotId ? 'admin.bot_packages.update_title' : 'admin.bot_packages.upload_title')}
			description={t(info ? 'admin.bot_packages.review_description' : 'admin.bot_packages.upload_description')}
			size="lg"
			footer={
				!info ? (
					<Button variant="outline" onClick={close}>
						{t('common.cancel')}
					</Button>
				) : undefined
			}
		>
			{info && file ? (
				<Review key={info.package_sha256} file={file} info={info} updateBotId={updateBotId} onBack={reset} onDone={close} />
			) : (
				<div className="space-y-3 p-6">
					<DropZone busy={inspect.isPending} onFile={pick} />
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
					<p className="text-xs text-muted-foreground">{t('admin.bot_packages.upload_hint', { size: policy.max_package_mb })}</p>
				</div>
			)}
		</ModalShell>
	);
}

function DropZone({ busy, onFile }: { busy: boolean; onFile: (f: File) => void }) {
	const { t } = useTranslation();
	const input = useRef<HTMLInputElement>(null);
	const [over, setOver] = useState(false);
	const onDrop = (e: DragEvent) => {
		e.preventDefault();
		setOver(false);
		const f = e.dataTransfer.files?.[0];
		if (f) onFile(f);
	};
	return (
		<div
			onDragOver={(e) => {
				e.preventDefault();
				setOver(true);
			}}
			onDragLeave={() => setOver(false)}
			onDrop={onDrop}
			className={`flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-10 text-center transition-colors ${
				over ? 'border-ring bg-secondary' : 'border-border'
			}`}
		>
			{busy ? <IconLoader className="animate-spin text-muted-foreground" /> : <IconUpload className="text-muted-foreground" />}
			<p className="text-sm text-foreground">{t(busy ? 'admin.bot_packages.checking' : 'admin.bot_packages.drop_here')}</p>
			<Button variant="outline" size="sm" disabled={busy} onClick={() => input.current?.click()}>
				{t('admin.bot_packages.choose_file')}
			</Button>
			<input
				ref={input}
				type="file"
				accept=".covebot,application/zip,application/octet-stream"
				className="sr-only"
				aria-label={t('admin.bot_packages.choose_file')}
				data-testid="bot-package-input"
				onChange={(e) => {
					const f = e.target.files?.[0];
					e.target.value = '';
					if (f) onFile(f);
				}}
			/>
		</div>
	);
}

interface ReviewProps {
	file: File;
	info: BotPackageInspect;
	updateBotId?: string;
	onBack: () => void;
	onDone: () => void;
}

function Review({ file, info, updateBotId, onBack, onDone }: ReviewProps) {
	const { t } = useTranslation();
	const install = useBotPackageInstall();
	const update = useBotPackageUpdate();
	const userId = useAuthStore((s) => s.user?.id ?? '');
	const channels = useChannelStore((s) => s.channels);
	const groups = channels.filter((c) => !isDirectMessage(c) && !isSavedChannel(c));

	const target = updateBotId ?? info.existing?.bot_id;
	const isUpdate = Boolean(target);
	const existing = info.existing;
	// An update only asks for the settings that are new; the others keep their values.
	const fields = isUpdate ? info.settings.filter((s) => existing?.new_settings.includes(s.key)) : info.settings;
	const [draft, setDraft] = useState<MarketplaceDraft>(() => initialDraft(fields));
	const [picked, setPicked] = useState<string[]>([]);
	// Anyone on the server can find a new bot unless the admin switches that off here.
	const [listed, setListed] = useState(true);
	const [username, setUsername] = useState(info.username);
	const [formError, setFormError] = useState<{ key: string; message: string } | undefined>();
	const [error, setError] = useState('');
	const [askPassword, setAskPassword] = useState(false);
	const busy = install.isPending || update.isPending;

	const cannotUpdate = isUpdate && existing !== undefined && !existing.is_update;
	const blocked = info.blocked;
	const newPerms = existing?.permission_diff;

	const run = async (password: string) => {
		const settings = buildPackageConfig(fields, draft, 'install');
		const base = { package_sha256: info.package_sha256, permissions: info.permissions, password: password || undefined };
		if (isUpdate && target) {
			await update.mutateAsync({ botId: target, file, approval: { ...base, settings } });
			toast.success(t('admin.bot_packages.updated_toast', { version: info.version }));
		} else {
			await install.mutateAsync({ file, approval: { ...base, settings, channels: picked, listed, username: username.trim() || undefined } });
			toast.success(t('admin.bot_packages.installed_toast', { name: info.name }));
		}
		onDone();
	};

	const submit = async () => {
		const miss = firstMissing(fields, draft);
		if (miss) {
			setFormError({ key: miss.key, message: t('admin.marketplace.reasons.required') });
			return;
		}
		setFormError(undefined);
		setError('');
		if (info.has_code) {
			setAskPassword(true);
			return;
		}
		try {
			await run('');
		} catch (err) {
			fail(err);
		}
	};

	const fail = (err: unknown) => {
		const d = configErrorDetails(err);
		if (d) {
			const message = t('admin.marketplace.reasons.' + d.reason, { defaultValue: t('admin.marketplace.reasons.invalid') });
			setFormError({ key: d.key, message });
			setError(t('admin.marketplace.config_invalid', { field: d.key, reason: message }));
			return;
		}
		setError(packageErrorMessage(t, err));
	};

	const toggle = (id: string, on: boolean) => setPicked((p) => (on ? [...p, id] : p.filter((x) => x !== id)));

	const sameVersion = isUpdate && existing?.same_version === true;
	const actionLabel = sameVersion
		? t('admin.bot_packages.already_installed')
		: isUpdate
			? t('admin.bot_packages.update_to', { version: info.version })
			: t('admin.bot_packages.install');
	// Why this package cannot be installed, if it cannot. Keyed by the server's `blocked` reason, so a new reason only needs a new
	// admin.bot_packages.blocked.<reason> string. Shown at the top and again next to the button.
	// `owner_required` is the name older servers use for admin_required.
	const blockedKey = blocked === 'owner_required' ? 'admin_required' : blocked;
	const blockedReason = blockedKey && (!isUpdate || blockedKey !== 'limit_reached') ? t(`admin.bot_packages.blocked.${blockedKey}`) : undefined;
	const updateReason =
		cannotUpdate && existing
			? t(existing.same_version ? 'admin.bot_packages.same_version' : 'admin.bot_packages.older_version', {
					installed: existing.version,
					version: info.version,
					username: existing.username,
				})
			: undefined;
	const cannotInstall = blockedReason ?? updateReason;
	const disabled = busy || cannotInstall !== undefined;

	// A required field is empty: bring it into view, because with many settings it is usually off screen.
	const settingsRef = useRef<HTMLElement>(null);
	useEffect(() => {
		if (!formError) return;
		const el = settingsRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]');
		el?.scrollIntoView?.({ block: 'center' });
		el?.focus({ preventScroll: true });
	}, [formError]);

	return (
		<>
			<div className="space-y-5 p-6">
				<div className="flex items-start gap-3">
					{info.avatar_url ? (
						<img src={info.avatar_url} alt="" width={48} height={48} className="h-12 w-12 shrink-0 rounded-xl bg-secondary" />
					) : (
						<div aria-hidden className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-secondary text-lg font-semibold text-muted-foreground">
							{info.name.slice(0, 1).toUpperCase()}
						</div>
					)}
					<div className="min-w-0">
						<div className="break-words text-base font-semibold text-foreground">{info.name}</div>
						<div className="text-xs text-muted-foreground">
							{t('admin.marketplace.version', { version: info.version })} - {t('admin.marketplace.by', { author: info.author })} -{' '}
							{t(`admin.bot_packages.kind.${info.kind}`)}
						</div>
						<p className="mt-1 text-sm text-muted-foreground">{info.description}</p>
					</div>
				</div>

				{blockedReason && (
					<p role="alert" className="rounded-lg bg-secondary px-3 py-2 text-sm text-foreground">
						{blockedReason}
					</p>
				)}
				{isUpdate && existing && (
					<p className="rounded-lg bg-secondary px-3 py-2 text-sm text-foreground">
						{t(
							existing.is_update
								? 'admin.bot_packages.is_update'
								: existing.same_version
									? 'admin.bot_packages.same_version'
									: 'admin.bot_packages.older_version',
							{ installed: existing.version, version: info.version, username: existing.username },
						)}
					</p>
				)}
				{info.has_code && (
					<p className="text-xs text-muted-foreground">
						{t(info.signed ? 'admin.bot_packages.signed' : info.signature_present ? 'admin.bot_packages.signature_unchecked' : 'admin.bot_packages.unsigned')}
					</p>
				)}

				<section className="space-y-2">
					<h3 className="text-sm font-semibold text-foreground">{t('admin.bot_packages.permissions')}</h3>
					<BotPackagePermissions permissions={info.permissions} added={isUpdate && !diffIsEmpty(newPerms) ? newPerms : undefined} />
					{isUpdate && !diffIsEmpty(newPerms) && <p className="text-xs text-muted-foreground">{t('admin.bot_packages.approve_new')}</p>}
				</section>

				{info.commands.length > 0 && (
					<section className="space-y-1">
						<h3 className="text-sm font-semibold text-foreground">{t('admin.marketplace.commands')}</h3>
						<ul className="space-y-0.5 text-sm text-muted-foreground">
							{info.commands.map((c) => (
								<li key={c.name}>
									<span dir="ltr" className="font-mono text-foreground">/{c.name}</span>
									{c.description ? ` - ${c.description}` : ''}
								</li>
							))}
						</ul>
					</section>
				)}

				{fields.length > 0 && !cannotInstall && (
					<section ref={settingsRef} className="space-y-3">
						<h3 className="text-sm font-semibold text-foreground">{t('admin.marketplace.settings')}</h3>
						<MarketplaceConfigForm
							fields={fields}
							draft={draft}
							disabled={busy}
							error={formError}
							secrets={secretState(fields)}
							onChange={(k, v) => {
								setDraft((d) => ({ ...d, [k]: v }));
								if (formError?.key === k) setFormError(undefined);
							}}
						/>
					</section>
				)}

				{!isUpdate && !cannotInstall && (
					<>
						<FormField label={t('admin.bot_packages.username')} hint={t('admin.bot_packages.username_hint')}>
							{(c) => (
								<Input {...c} dir="ltr" value={username} disabled={busy} maxLength={32} autoComplete="off" spellCheck={false} onChange={(e) => setUsername(e.target.value)} />
							)}
						</FormField>
						<BotListedRow checked={listed} onCheckedChange={setListed} disabled={busy} />
						<section className="space-y-2">
							<h3 className="text-sm font-semibold text-foreground">{t('admin.bot_packages.add_to_chats')}</h3>
							{groups.length === 0 ? (
								<p className="text-sm text-muted-foreground">{t('admin.bot_packages.no_chats')}</p>
							) : (
								<ul className="max-h-40 space-y-1 overflow-y-auto pe-1">
									{groups.map((ch) => {
										const id = `pkg-chat-${ch.id}`;
										return (
											<li key={ch.id} className="flex items-center gap-2 text-sm">
												<Checkbox id={id} checked={picked.includes(ch.id)} disabled={busy} onCheckedChange={(v) => toggle(ch.id, v === true)} />
												<label htmlFor={id} className="min-w-0 flex-1 truncate text-foreground">
													{getChannelDisplayName(ch, userId)}
												</label>
											</li>
										);
									})}
								</ul>
							)}
							<p className="text-xs text-muted-foreground">{t('admin.bot_packages.add_to_chats_hint')}</p>
						</section>
					</>
				)}

				{error && (
					<p role="alert" className="text-sm text-destructive">
						{error}
					</p>
				)}
			</div>
			<div className="flex flex-wrap items-center justify-end gap-2 border-t border-border px-6 py-4">
				{cannotInstall && (
					<p id="bot-install-reason" data-testid="bot-install-reason" className="min-w-0 flex-1 basis-60 text-sm text-muted-foreground">
						{cannotInstall}
					</p>
				)}
				<Button variant="outline" disabled={busy} onClick={onBack}>
					{t('admin.bot_packages.back')}
				</Button>
				<Button disabled={disabled} aria-describedby={cannotInstall ? 'bot-install-reason' : undefined} onClick={submit}>
					{busy && <IconLoader className="animate-spin" />}
					{actionLabel}
				</Button>
			</div>
			{askPassword && (
				<StepUpDialog
					open
					onOpenChange={(o) => !o && setAskPassword(false)}
					title={t('admin.bot_packages.confirm_code_title')}
					description={t('admin.bot_packages.confirm_code_description')}
					confirmLabel={actionLabel}
					onSubmit={async ({ password }) => {
						try {
							await run(password);
						} catch (err) {
							// A wrong password is shown inside the dialog; anything else is shown here and the dialog closes.
							if (/password|attempts/i.test((err as Error).message ?? '')) throw err;
							fail(err);
						}
					}}
				/>
			)}
		</>
	);
}
