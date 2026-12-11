import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { botKeys } from '@/domains/bots/api/bots.api';
import {
	botPackageInspect,
	botPackageInstall,
	botPackageKeys,
	botPackageList,
	botPackageLogs,
	botPackagePatch,
	botPackageUninstall,
	botPackageUpdate,
	type BotPackageUpdateApproval,
} from './bot-packages.api';
import type { BotPackageApproval } from '../types/bot-packages.types';
import type { MarketplaceConfig } from '../types/marketplace.types';

/** The list refreshes every 15 seconds while the panel is open, so usage and a bot switched off by the server show up. */
export const useBotPackages = () =>
	useQuery({ queryKey: botPackageKeys.list(), queryFn: botPackageList, refetchInterval: 15_000 });

export const useBotPackageLogs = (botId: string) =>
	useQuery({ queryKey: botPackageKeys.logs(botId), queryFn: () => botPackageLogs(botId), refetchInterval: 10_000 });

export const useBotPackageInspect = () => useMutation({ mutationFn: (file: File) => botPackageInspect(file) });

/** Every change refreshes the uploaded bots and the Bots list. */
function useBotPackageMutation<V, R>(fn: (v: V) => Promise<R>) {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: fn,
		onSuccess: () =>
			Promise.all([qc.invalidateQueries({ queryKey: botPackageKeys.all }), qc.invalidateQueries({ queryKey: botKeys.all })]),
	});
}

export const useBotPackageInstall = () =>
	useBotPackageMutation((v: { file: File; approval: BotPackageApproval }) => botPackageInstall(v.file, v.approval));
export const useBotPackageUpdate = () =>
	useBotPackageMutation((v: { botId: string; file: File; approval: BotPackageUpdateApproval }) =>
		botPackageUpdate(v.botId, v.file, v.approval),
	);
export const useBotPackagePatch = () =>
	useBotPackageMutation((v: { botId: string; enabled?: boolean; settings?: MarketplaceConfig; password?: string }) =>
		botPackagePatch(v.botId, { enabled: v.enabled, settings: v.settings, password: v.password }),
	);
export const useBotPackageUninstall = () => useBotPackageMutation((botId: string) => botPackageUninstall(botId));
