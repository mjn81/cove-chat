import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
	adminAddPeer,
	adminAudit,
	adminCreateInvite,
	adminFederation,
	adminPeerAction,
	adminGetConfig,
	adminGrantAdmin,
	adminKeys,
	adminListAdmins,
	adminListInvites,
	adminOverview,
	adminRevokeAdmin,
	adminRevokeInvite,
	adminSendNotice,
	adminRestartServer,
	adminStartUpdate,
	adminTransferOwner,
	adminUpdateConfig,
	adminUpdateInfo,
	adminUploadUpdate,
} from './admin.api';
import type { ConfigValue, CreateInviteInput, FederationPeerAction } from '../types/admin.types';

/** Federation state and peers, refreshed while the section is open. */
export const useAdminFederation = () =>
	useQuery({ queryKey: adminKeys.federation(), queryFn: adminFederation, refetchInterval: 15_000 });

export function useAddFederationPeer() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (domain: string) => adminAddPeer(domain),
		// A failed first contact is recorded too, so refresh either way.
		onSettled: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

export function useFederationPeerAction() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (v: { domain: string; action: FederationPeerAction; password?: string; keyId?: string }) =>
			adminPeerAction(v.domain, v.action, { password: v.password, key_id: v.keyId }),
		onSettled: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

/** Dashboard numbers for the Overview section. */
export const useAdminOverview = () =>
	useQuery({ queryKey: adminKeys.overview(), queryFn: adminOverview, refetchInterval: 30_000 });

/** Editable server settings with their saved values. */
export const useAdminConfig = () =>
	useQuery({ queryKey: adminKeys.config(), queryFn: adminGetConfig });

/** Saves settings; refreshes the config, overview (registration mode) and audit views. */
export function useUpdateAdminConfig() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (v: { changes: Record<string, ConfigValue>; password?: string }) =>
			adminUpdateConfig(v.changes, v.password),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

/** Invitation codes, flattened across pages; `fetchNextPage` loads older ones. */
export const useAdminInvites = () =>
	useInfiniteQuery({
		queryKey: adminKeys.invites(),
		queryFn: ({ pageParam }) => adminListInvites(pageParam),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (last) => last.next_cursor || undefined,
		select: (data) => data.pages.flatMap((p) => p.items ?? []),
	});

export function useCreateInvite() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (input: CreateInviteInput) => adminCreateInvite(input),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

export function useRevokeInvite() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (code: string) => adminRevokeInvite(code),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

/** The audit trail, flattened across pages; `fetchNextPage` loads older entries. */
export const useAdminAudit = () =>
	useInfiniteQuery({
		queryKey: adminKeys.audit(),
		queryFn: ({ pageParam }) => adminAudit(pageParam),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (last) => last.next_cursor || undefined,
		select: (data) => data.pages.flatMap((p) => p.items ?? []),
	});

export const useAdminAccounts = () =>
	useQuery({ queryKey: adminKeys.admins(), queryFn: adminListAdmins });

export function useGrantAdmin() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (v: { username: string; password: string; role?: 'admin' | 'moderator' }) =>
			adminGrantAdmin(v.username, v.password, v.role),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

export function useRevokeAdmin() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (v: { username: string; password: string }) =>
			adminRevokeAdmin(v.username, v.password),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

export function useTransferOwner() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (v: { username: string; password: string; confirm: string }) =>
			adminTransferOwner(v.username, v.password, v.confirm),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.all }),
	});
}

/** Sends a server-wide notice; the audit log gains an entry, so it is refreshed. */
export function useSendNotice() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (text: string) => adminSendNotice(text),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.audit() }),
	});
}

/**
 * Server update status. While this browser is installing `target`, it polls every 1.5 s until the server answers
 * idle on that version; a failed poll is expected during the restart, so retries are off and the previous data is
 * kept.
 *
 * @param target - Version being installed by this browser, or null when it started no update.
 */
export const useServerUpdate = (target: string | null = null) =>
	useQuery({
		queryKey: adminKeys.update(),
		queryFn: () => adminUpdateInfo(),
		staleTime: 60_000,
		retry: target === null ? 1 : false,
		refetchInterval: (query) => {
			if (target === null) return false;
			const data = query.state.data;
			return data?.state === 'idle' && data.current_version === target ? false : 1500;
		},
	});

/** "Check now": re-queries GitHub and stores the answer in the update query. */
export function useCheckServerUpdate() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: () => adminUpdateInfo(true),
		onSuccess: (info) => {
			qc.setQueryData(adminKeys.update(), info);
			void qc.invalidateQueries({ queryKey: adminKeys.audit() });
		},
	});
}

/** Owner only: starts the update job. Progress then comes from {@link useServerUpdate}. */
export function useStartServerUpdate() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: ({ source = 'release', password }: { source?: 'release' | 'upload'; password: string }) =>
			adminStartUpdate(source, password),
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.update() }),
	});
}

/** Owner only: uploads a release file for an offline update; the update status then shows it as staged. */
export function useUploadServerUpdate() {
	const qc = useQueryClient();
	return useMutation({
		mutationFn: adminUploadUpdate,
		onSuccess: () => qc.invalidateQueries({ queryKey: adminKeys.update() }),
	});
}

/** Owner only: asks the server to restart. Use {@link adminOverview} polling to detect when it is back. */
export function useRestartServer() {
	return useMutation({ mutationFn: (password: string) => adminRestartServer(password) });
}
