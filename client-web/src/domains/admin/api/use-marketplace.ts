import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { botKeys } from '@/domains/bots/api/bots.api';
import {
	marketplaceConfigure,
	marketplaceInstall,
	marketplaceInstalled,
	marketplaceKeys,
	marketplaceList,
	marketplaceUninstall,
	marketplaceUpdate,
} from './marketplace.api';
import type { MarketplaceConfig } from '../types/marketplace.types';

export const useMarketplaceList = () => useQuery({ queryKey: marketplaceKeys.list(), queryFn: () => marketplaceList() });
export const useMarketplaceInstalled = () => useQuery({ queryKey: marketplaceKeys.installed(), queryFn: marketplaceInstalled });

/** Every change refreshes the catalog (install badges), the installed list and the Bots list. */
function useMarketplaceMutation<V, R>(fn: (v: V) => Promise<R>) {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: fn,
		onSuccess: () =>
			Promise.all([
				qc.invalidateQueries({ queryKey: marketplaceKeys.all }),
				qc.invalidateQueries({ queryKey: botKeys.all }),
			]),
	});
}

/** Fetches the catalog again, bypassing the server's cache (the "Refresh" button). */
export function useRefreshMarketplace() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: () => marketplaceList(true),
		onSuccess: (data) => {
			qc.setQueryData(marketplaceKeys.list(), data);
			return qc.invalidateQueries({ queryKey: marketplaceKeys.installed() });
		},
	});
}

export const useMarketplaceInstall = () =>
	useMarketplaceMutation((v: { id: string; config: MarketplaceConfig; listed?: boolean }) => marketplaceInstall(v.id, v.config, v.listed));
export const useMarketplaceConfigure = () =>
	useMarketplaceMutation((v: { botId: string; config: MarketplaceConfig }) => marketplaceConfigure(v.botId, v.config));
export const useMarketplaceUpdate = () =>
	useMarketplaceMutation((v: { botId: string; config?: MarketplaceConfig }) => marketplaceUpdate(v.botId, v.config));
export const useMarketplaceUninstall = () => useMarketplaceMutation((botId: string) => marketplaceUninstall(botId));
