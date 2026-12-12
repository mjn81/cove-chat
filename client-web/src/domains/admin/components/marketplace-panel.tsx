import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconLoader, IconRefresh } from '@cove-suite/icons';

import { EmptyState, SearchField, Badge, Button, NativeSelect } from '@cove-suite/ui';
import { useAuthStore } from '@/store/store';
import { canInstallBots } from '../lib/roles';
import { useMarketplaceInstalled, useMarketplaceList, useRefreshMarketplace } from '../api/use-marketplace';
import type { MarketplaceItem } from '../types/marketplace.types';
import { adminErrorMessage } from '../utils/admin-errors';
import { filterItems, localizedText } from '../utils/marketplace';
import { MarketplaceDetail } from './marketplace-detail';

/** The bot's picture (the server sends it inline); without one, or when it cannot be shown, a tile with the initial. */
function BotAvatar({ src, name }: { src: string; name: string }) {
	const [failed, setFailed] = useState(false);
	if (!src || failed) {
		return (
			<div
				aria-hidden
				className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-secondary text-lg font-semibold text-muted-foreground"
			>
				{name.trim().slice(0, 1).toUpperCase()}
			</div>
		);
	}
	return <img src={src} alt="" width={48} height={48} className="h-12 w-12 shrink-0 rounded-xl bg-secondary" onError={() => setFailed(true)} />;
}

function Card({ item, onOpen }: { item: MarketplaceItem; onOpen: () => void }) {
	const { t, i18n } = useTranslation();
	const text = localizedText(item, i18n.language);
	const installed = item.installs.length > 0;
	const update = item.installs.some((i) => i.update_available);
	return (
		<li>
			<button
				type="button"
				onClick={onOpen}
				className="flex h-full w-full flex-col gap-3 rounded-xl bg-card p-4 text-start transition-colors hover:bg-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
			>
				<div className="flex items-center gap-3">
					<BotAvatar src={item.avatar_url} name={text.name} />
					<div className="min-w-0">
						<div className="line-clamp-2 break-words font-semibold text-foreground">{text.name}</div>
						<div className="flex flex-wrap gap-x-2 text-xs text-muted-foreground">
							<span>{t(`admin.marketplace.categories.${item.category}`, { defaultValue: item.category })}</span>
							<span>{t('admin.marketplace.version', { version: item.version })}</span>
						</div>
					</div>
				</div>
				<p className="line-clamp-3 text-sm text-muted-foreground">{text.short}</p>
				<div className="mt-auto flex flex-wrap gap-1.5">
					{installed && <Badge>{t('admin.marketplace.installed')}</Badge>}
					{update && <Badge variant="outline">{t('admin.marketplace.update_available')}</Badge>}
					{!item.compatible && <Badge variant="secondary">{t('admin.marketplace.needs_newer_badge', { version: item.min_server_version })}</Badge>}
				</div>
			</button>
		</li>
	);
}

/**
 * Server admin > Marketplace: ready-made bots from covechat.dev. They are declarative (no code from the internet runs),
 * installed as ordinary bot accounts owned by the admin who installs them.
 */
export function MarketplacePanel() {
	const { t, i18n } = useTranslation();
	const list = useMarketplaceList();
	const installed = useMarketplaceInstalled();
	const refresh = useRefreshMarketplace();
	const canInstall = canInstallBots(useAuthStore((s) => s.user?.server_role));
	const [query, setQuery] = useState('');
	const [category, setCategory] = useState('all');
	const [openId, setOpenId] = useState<string | null>(null);

	if (list.isLoading) return <IconLoader className="animate-spin text-muted-foreground" />;
	const data = list.data;
	if (!data) {
		return <p className="text-sm text-muted-foreground">{list.error ? adminErrorMessage(t, list.error) : t('admin.marketplace.unavailable')}</p>;
	}
	if (!data.enabled) {
		return (
			<EmptyState title={t('admin.marketplace.disabled_title')} description={t('admin.marketplace.disabled_description')} />
		);
	}

	const items = filterItems(data.items, query, category, i18n.language);
	const open = data.items.find((i) => i.id === openId) ?? null;
	const offline = data.source !== 'remote';

	return (
		<div className="space-y-5">
			<p className="text-sm text-muted-foreground">{t('admin.marketplace.description')}</p>

			{offline && (
				<div role="status" className="rounded-xl bg-secondary px-4 py-3 text-sm text-foreground">
					<p className="font-medium">
						{t(data.source === 'stale' ? 'admin.marketplace.showing_saved' : 'admin.marketplace.showing_builtin')}
					</p>
					{data.error && <p className="text-muted-foreground">{t(`admin.marketplace.problems.${data.error}`, { defaultValue: t('admin.marketplace.problems.fetch_failed') })}</p>}
				</div>
			)}

			<div className="flex flex-wrap items-center gap-2">
				<SearchField
					className="min-w-[12rem] flex-1"
					value={query}
					onValueChange={setQuery}
					placeholder={t('admin.marketplace.search')}
					aria-label={t('admin.marketplace.search')}
					clearLabel={t('common.clear')}
				/>
				<NativeSelect
					wrapperClassName="w-44"
					value={category}
					onChange={(e) => setCategory(e.target.value)}
					aria-label={t('admin.marketplace.category')}
				>
					<option value="all">{t('admin.marketplace.all_categories')}</option>
					{data.categories.map((c) => (
						<option key={c} value={c}>
							{t(`admin.marketplace.categories.${c}`, { defaultValue: c })}
						</option>
					))}
				</NativeSelect>
				{canInstall && <Button
					variant="outline"
					size="icon"
					aria-label={t('admin.marketplace.refresh')}
					title={t('admin.marketplace.refresh')}
					disabled={refresh.isPending}
					onClick={() => refresh.mutateAsync().catch((err) => toast.error(adminErrorMessage(t, err)))}
				>
					{refresh.isPending ? <IconLoader className="animate-spin" /> : <IconRefresh />}
				</Button>}
			</div>

			{items.length === 0 ? (
				<EmptyState
					title={t(data.items.length === 0 ? 'admin.marketplace.empty_title' : 'admin.marketplace.no_match_title')}
					description={t(data.items.length === 0 ? 'admin.marketplace.empty_description' : 'admin.marketplace.no_match_description')}
				/>
			) : (
				<ul className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
					{items.map((item) => (
						<Card key={item.id} item={item} onOpen={() => setOpenId(item.id)} />
					))}
				</ul>
			)}

			<MarketplaceDetail item={open} installed={installed.data?.items ?? []} onClose={() => setOpenId(null)} />
		</div>
	);
}
