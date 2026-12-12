import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconLoader, IconUpload } from '@cove-suite/icons';

import { EmptyState, Button } from '@cove-suite/ui';
import { Avatar } from '@/components/Avatar';
import { useAuthStore } from '@/store/store';
import { canInstallBots } from '../lib/roles';
import { useBotPackages } from '../api/use-bot-packages';
import type { BotPackageItem } from '../types/bot-packages.types';
import { adminErrorMessage } from '../utils/admin-errors';
import { BotPackageDetail } from './bot-package-detail';
import { BotPackageUpload } from './bot-package-upload';

function Row({ item, onOpen }: { item: BotPackageItem; onOpen: () => void }) {
	const { t } = useTranslation();
	return (
		<li>
			<button
				type="button"
				onClick={onOpen}
				className="flex h-full w-full flex-col gap-3 rounded-xl bg-card p-4 text-start transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
			>
				<div className="flex items-center gap-3">
					<Avatar userId={item.bot_id} avatarId={item.avatar_id} size={48} />
					<div className="min-w-0">
						<div className="line-clamp-2 break-words font-semibold text-foreground">{item.name}</div>
						<div className="flex flex-wrap gap-x-2 text-xs text-muted-foreground">
							<span>{t('admin.marketplace.version', { version: item.version })}</span>
							<span>{t(`admin.bot_packages.kind.${item.kind}`)}</span>
						</div>
					</div>
				</div>
				<p className="line-clamp-2 text-sm text-muted-foreground">{item.description}</p>
				<p className="mt-auto text-xs text-muted-foreground">
					{item.enabled
						? t('admin.bot_packages.status_on_short')
						: t(`admin.bot_packages.status_row_${item.disabled_reason ?? 'none'}`, { defaultValue: t('admin.bot_packages.status_off_short') })}
				</p>
			</button>
		</li>
	);
}

/**
 * Server admin > Uploaded bots: bots the admins brought themselves as .covebot packages. Admins and the owner can add, change and
 * remove them; moderators see the list and can switch a bot off (docs/design/bot-packages.md).
 */
export function BotPackagesPanel() {
	const { t } = useTranslation();
	const list = useBotPackages();
	const role = useAuthStore((s) => s.user?.server_role);
	const canInstall = canInstallBots(role);
	const [uploading, setUploading] = useState(false);
	const [openId, setOpenId] = useState<string | null>(null);

	if (list.isLoading) return <IconLoader className="animate-spin text-muted-foreground" />;
	const data = list.data;
	if (!data) {
		return <p className="text-sm text-muted-foreground">{list.error ? adminErrorMessage(t, list.error) : t('admin.bot_packages.unavailable')}</p>;
	}
	const open = data.items.find((i) => i.bot_id === openId) ?? null;

	return (
		<div className="space-y-5">
			<div className="flex flex-wrap items-start justify-between gap-3">
				<p className="max-w-prose text-sm text-muted-foreground">
					{t(data.policy.code_enabled ? 'admin.bot_packages.description' : 'admin.bot_packages.description_no_code')}
				</p>
				{data.policy.enabled && canInstall && (
					<Button onClick={() => setUploading(true)}>
						<IconUpload />
						{t('admin.bot_packages.upload')}
					</Button>
				)}
			</div>

			{!data.policy.enabled && (
				<EmptyState title={t('admin.bot_packages.disabled_title')} description={t('admin.bot_packages.disabled_description')} />
			)}
			{data.policy.enabled && data.items.length === 0 && (
				<EmptyState title={t('admin.bot_packages.empty_title')} description={t('admin.bot_packages.empty_description')} />
			)}
			{data.items.length > 0 && (
				<ul className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
					{data.items.map((item) => (
						<Row key={item.bot_id} item={item} onOpen={() => setOpenId(item.bot_id)} />
					))}
				</ul>
			)}

			{canInstall && <BotPackageUpload open={uploading} onClose={() => setUploading(false)} policy={data.policy} />}
			<BotPackageDetail item={open} policy={data.policy} canInstall={canInstall && data.policy.can_install !== false} onClose={() => setOpenId(null)} />
		</div>
	);
}
