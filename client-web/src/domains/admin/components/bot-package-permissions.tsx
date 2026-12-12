import { useTranslation } from 'react-i18next';

import type { BotPermissions, PermissionDiff } from '../types/bot-packages.types';
import { formatBytes, readsMessages } from '../utils/bot-packages';

interface Props {
	permissions: BotPermissions;
	/** What a new version adds; those lines are marked as new. */
	added?: PermissionDiff;
}

/** What the bot may do, in plain sentences. The admin approves exactly this list. */
export function BotPackagePermissions({ permissions, added }: Props) {
	const { t } = useTranslation();
	const rows: { key: string; text: string; isNew: boolean }[] = [];
	for (const e of permissions.events) {
		rows.push({ key: `e:${e}`, text: t(`admin.bot_packages.perm.event.${e}`, { defaultValue: e }), isNew: added?.events.includes(e) ?? false });
	}
	for (const a of permissions.actions) {
		rows.push({ key: `a:${a}`, text: t(`admin.bot_packages.perm.action.${a}`, { defaultValue: a }), isNew: added?.actions.includes(a) ?? false });
	}
	for (const h of permissions.network_allow) {
		rows.push({ key: `n:${h}`, text: h.startsWith('*.') ? t('admin.bot_packages.perm.network_wildcard', { host: h.slice(2) }) : t('admin.bot_packages.perm.network', { host: h }), isNew: added?.network_allow.includes(h) ?? false });
	}
	if (permissions.storage_kb > 0) {
		rows.push({
			key: 'storage',
			text: t('admin.bot_packages.perm.storage', { size: formatBytes(permissions.storage_kb * 1024) }),
			isNew: (added?.storage_kb ?? 0) > 0,
		});
	}
	if (rows.length === 0) {
		return <p className="text-sm text-muted-foreground">{t('admin.bot_packages.perm.none')}</p>;
	}
	return (
		<div className="space-y-2">
			<ul className="space-y-1 text-sm text-foreground">
				{rows.map((r) => (
					<li key={r.key} className="flex gap-2">
						<span aria-hidden className="mt-2 h-1 w-1 shrink-0 rounded-full bg-muted-foreground" />
						<span>
							{r.text}
							{r.isNew && <strong className="ms-2 text-xs font-semibold text-foreground">{t('admin.bot_packages.perm.new')}</strong>}
						</span>
					</li>
				))}
			</ul>
			{readsMessages(permissions) && (
				<p className="rounded-lg bg-secondary px-3 py-2 text-xs text-foreground">{t('admin.bot_packages.perm.reads_warning')}</p>
			)}
		</div>
	);
}
