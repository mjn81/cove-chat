import { apiClient, request } from '@/api/client';
import type { MarketplaceConfig, MarketplaceInstalled, MarketplaceList } from '../types/marketplace.types';

export const marketplaceKeys = {
	all: ['admin', 'marketplace'] as const,
	list: () => ['admin', 'marketplace', 'list'] as const,
	installed: () => ['admin', 'marketplace', 'installed'] as const,
};

/** The catalog; `refresh` asks the server to fetch it again instead of using its one-hour copy. */
export const marketplaceList = (refresh = false) =>
	request<MarketplaceList>(apiClient.get('/api/admin/marketplace', { params: refresh ? { refresh: 1 } : {} }));

export const marketplaceInstalled = () =>
	request<{ items: MarketplaceInstalled[] }>(apiClient.get('/api/admin/marketplace/installed'));

export const marketplaceInstall = (id: string, config: MarketplaceConfig, listed = true) =>
	request<MarketplaceInstalled>(apiClient.post('/api/admin/marketplace/install', { id, config, listed }));

export const marketplaceConfigure = (botId: string, config: MarketplaceConfig) =>
	request<MarketplaceInstalled>(apiClient.patch(`/api/admin/marketplace/installed/${encodeURIComponent(botId)}`, { config }));

export const marketplaceUpdate = (botId: string, config: MarketplaceConfig = {}) =>
	request<MarketplaceInstalled>(apiClient.post(`/api/admin/marketplace/installed/${encodeURIComponent(botId)}/update`, { config }));

export const marketplaceUninstall = (botId: string) =>
	request<{ status: string }>(apiClient.delete(`/api/admin/marketplace/installed/${encodeURIComponent(botId)}`));
