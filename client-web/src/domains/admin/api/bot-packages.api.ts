import { apiClient, request } from '@/api/client';
import type { BotLogLine, BotPackageApproval, BotPackageInspect, BotPackageItem, BotPackageList } from '../types/bot-packages.types';
import type { MarketplaceConfig } from '../types/marketplace.types';

export const botPackageKeys = {
	all: ['admin', 'bot-packages'] as const,
	list: () => ['admin', 'bot-packages', 'list'] as const,
	logs: (botId: string) => ['admin', 'bot-packages', 'logs', botId] as const,
};

const multipart = { headers: { 'Content-Type': 'multipart/form-data' } };

function form(file: File, approval?: unknown): FormData {
	const data = new FormData();
	data.append('file', file, file.name || 'bot.covebot');
	if (approval !== undefined) data.append('approval', JSON.stringify(approval));
	return data;
}

export const botPackageList = () => request<BotPackageList>(apiClient.get('/api/admin/bot-packages'));

/** Checks a package completely and says what it asks for. Nothing is stored. */
export const botPackageInspect = (file: File) =>
	request<BotPackageInspect>(apiClient.post('/api/admin/bot-packages/inspect', form(file), multipart));

export const botPackageInstall = (file: File, approval: BotPackageApproval) =>
	request<BotPackageItem>(apiClient.post('/api/admin/bot-packages', form(file, approval), multipart));

export interface BotPackageUpdateApproval {
	package_sha256: string;
	permissions: BotPackageApproval['permissions'];
	settings?: MarketplaceConfig;
	password?: string;
}

export const botPackageUpdate = (botId: string, file: File, approval: BotPackageUpdateApproval) =>
	request<BotPackageItem>(apiClient.post(`/api/admin/bot-packages/${encodeURIComponent(botId)}/update`, form(file, approval), multipart));

export const botPackagePatch = (botId: string, body: { enabled?: boolean; settings?: MarketplaceConfig; password?: string }) =>
	request<BotPackageItem>(apiClient.patch(`/api/admin/bot-packages/${encodeURIComponent(botId)}`, body));

export const botPackageLogs = (botId: string) =>
	request<{ items: BotLogLine[] }>(apiClient.get(`/api/admin/bot-packages/${encodeURIComponent(botId)}/logs`, { params: { limit: 100 } }));

export const botPackageUninstall = (botId: string) =>
	request<{ status: string }>(apiClient.delete(`/api/admin/bot-packages/${encodeURIComponent(botId)}`));
