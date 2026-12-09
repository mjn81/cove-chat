// auth.slice.ts
import { queryClient } from '@/lib/query-client';
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import { apiLogin, apiRegister, apiLogout, apiMe, apiUpdateProfile, apiDeleteAccount, apiGetMyRelationships, apiGetIncomingRequests, apiRelationshipAction } from '@/api/client';
import type { AuthUser, RelationshipResponse, RelationshipAction } from '@/types/api';
import { isWails } from '@/utils/wails';

import { connectWS, disconnectWS } from './ws.manager';
import { useChannelStore } from './channels.slice';
import { clearDesktopSession, loadDesktopSession, saveDesktopSession } from '@/lib/desktop-session';
import { wipeLocalData } from '@/lib/wipe';
import { dropLocalSubscription } from '@/domains/push/lib/push-client';
import { evictStaleAvatars, prewarmAvatars } from '@/lib/avatarCache';
import { loadChannelCache } from '@/lib/channel-cache';
import { getCacheKey } from '@/lib/cacheCrypto';

// The web client authenticates via an httpOnly session cookie and never
// touches the token itself. The desktop (Wails) client still needs it in
// localStorage, since its webview doesn't reliably persist httpOnly cookies.
//
// The token is kept in memory and mirrored to the desktop shell's OS keystore (see lib/desktop-session.ts),
// never to localStorage, so a copied profile folder cannot yield a bearer token.
function persistDesktopToken(token: string | undefined) {
	if (!isWails() || !token) return;
	saveDesktopSession(token);
}

function clearDesktopToken() {
	if (!isWails()) return;
	clearDesktopSession();
}

export interface AuthSlice {
	user: AuthUser | null;
	isAuthLoading: boolean;
	relationships: RelationshipResponse[];
	incomingRequests: RelationshipResponse[];

	initAuth: () => Promise<void>;
	login: (u: string, p: string) => Promise<void>;
	register: (u: string, p: string, inviteCode?: string, captcha?: string, privacyNoticeVersion?: string) => Promise<void>;
	logout: () => Promise<void>;
	fetchRelationships: () => Promise<void>;
	fetchIncomingRequests: () => Promise<void>;
	relationshipAction: (userId: string, action: RelationshipAction) => Promise<RelationshipResponse>;
	updateUser: (data: {
		avatar_id?: string;
		avatar_ids?: string[];
		banner_color?: string;
		username?: string;
		custom_msg?: string;
		status_preference?: string;
		password?: string;
		old_password?: string;
		allow_channel_adds?: string;
		dm_permission?: string;
		friend_request_permission?: string;
		send_typing_indicators?: boolean;
		send_read_receipts?: boolean;
	}) => Promise<void>;
	updateStatus: (status: string) => void;
	/** Deletes the account after the server re-checks `password` (step-up). Rejects when it is wrong. */
	deleteAccount: (password: string) => Promise<void>;
}

export const useAuthStore = create<AuthSlice>()(
	persist(
		(set, get) => ({
			user: null,
			isAuthLoading: true,
			relationships: [],
			incomingRequests: [],

			initAuth: async () => {
				try {
					let saved = get().user;
					const hasShellSession = await loadDesktopSession();
					if (!saved && hasShellSession) {
						// Web storage was wiped but the shell still holds a session: rebuild the user from it.
						try {
							saved = await apiMe();
						} catch (err: any) {
							if (err?.status === 401) clearDesktopToken();
						}
						if (saved) set({ user: saved });
					}

					if (saved) {
						// Cold start: a returning user sees the app now, from what this device already has, instead of a loading
						// screen until the server answers. The session is verified below; a 401 still signs the user out.
						set({ isAuthLoading: false });
						// Open the cache key (its own IndexedDB) while the network works, so reading cached content has no wait left.
						void getCacheKey().catch(() => {});
						void loadChannelCache(saved.id).then((cached) => {
							const store = useChannelStore.getState();
							if (cached && store.channels.length === 0) useChannelStore.setState({ channels: cached });
						});
						// The channel list does not depend on the profile check, so request both at once.
						const channelsRefresh = useChannelStore.getState().refreshChannels().catch(() => {});
						// Channel keys arrive over the socket, so connect now rather than after the profile check.
						// (The desktop app has no token until the profile check returns one, so it connects after it.)
						const connectedEarly = !isWails() || !!saved.token;
						if (connectedEarly) connectWS(saved.token);
						try {
							// Verify session is still valid on server and get fresh data
							const fresh = await apiMe();
							set({ user: fresh });

							// Check for avatar updates and invalidate any deleted avatars on reload
							const savedAvatars = [
								...(saved.avatar_ids || []),
								...(saved.avatar_id ? [saved.avatar_id] : []),
							];
							const freshAvatars = [
								...(fresh.avatar_ids || []),
								...(fresh.avatar_id ? [fresh.avatar_id] : []),
							];
							// Evict any avatar that was present in saved state but is no longer in fresh state
							evictStaleAvatars(freshAvatars, savedAvatars).catch(() => {});
							// Pre-warm the cache for active avatars
							prewarmAvatars(freshAvatars).catch(() => {});

							if (!connectedEarly || fresh.token !== saved.token) connectWS(fresh.token);
							void channelsRefresh;
							get().fetchRelationships().catch(() => {});
							get().fetchIncomingRequests().catch(() => {});
						} catch (err: any) {
							// Only clear session if it's a definitive 401 Unauthorized
							// If it's a network error or 500, we keep the 'saved' user state
							// so the app doesn't flick back to login incorrectly.
							if (err?.status === 401) {
								set({ user: null, relationships: [], incomingRequests: [] });
								disconnectWS();
							} else {
								// Network error or server blip - stay "logged in" locally
								// but the UI will show connection errors via WS state.
								if (!connectedEarly) connectWS(saved.token);
								get().fetchRelationships().catch(() => {});
								get().fetchIncomingRequests().catch(() => {});
							}
						}
					}
				} finally {
					set({ isAuthLoading: false });
				}
			},

			login: async (u, p) => {
				const user = await apiLogin(u, p);
				set({ user });

				// Desktop only: the token is otherwise carried by the httpOnly
				// session cookie the backend just set, invisible to this code.
				persistDesktopToken(user.token);

				connectWS(user.token);
				useChannelStore.getState().refreshChannels();
				get().fetchRelationships();
				get().fetchIncomingRequests();
			},

			register: async (u, p, inviteCode, captcha, privacyNoticeVersion) => {
				await apiRegister(u, p, inviteCode, captcha, privacyNoticeVersion);
				await get().login(u, p);
			},

			logout: async () => {
				await apiLogout().catch(() => {});

				disconnectWS();
				useChannelStore.getState().resetChannels();
				queryClient.clear();
				clearDesktopToken();
				// The server dropped this session's push subscription with the session; drop the browser's own too.
				await dropLocalSubscription();
				// Nothing decrypted may outlive the session on this device.
				await wipeLocalData();

				set({ user: null, relationships: [], incomingRequests: [] });
			},

			fetchRelationships: async () => {
				try {
					const rels = await apiGetMyRelationships();
					set({ relationships: rels });
				} catch (e) {
					console.error('Failed to fetch relationships', e);
				}
			},

			fetchIncomingRequests: async () => {
				try {
					const reqs = await apiGetIncomingRequests();
					set({ incomingRequests: reqs });
				} catch (e) {
					console.error('Failed to fetch incoming requests', e);
				}
			},

			relationshipAction: async (userId: string, action: RelationshipAction) => {
				const res = await apiRelationshipAction(userId, action);
				await Promise.all([get().fetchRelationships(), get().fetchIncomingRequests()]);
				return res;
			},

			updateUser: async (data) => {
				const fresh = await apiUpdateProfile(data);
				set((state) => {
					if (!state.user) return { user: fresh };
					const updated = {
						...state.user,
						...fresh,
					};
					if ('avatar_id' in data) {
						updated.avatar_id = data.avatar_id ?? '';
					}
					if ('avatar_ids' in data) {
						updated.avatar_ids = data.avatar_ids ?? [];
					}
					return { user: updated };
				});

				// Keep every already-loaded channel's member_avatars snapshot for this
				// user in sync, so the deterministic fallback shows immediately in chat
				// bubbles, DM headers, sidebars, etc. instead of only after a reload.
				if ('avatar_id' in data) {
					const userId = get().user?.id;
					if (userId) {
						useChannelStore.getState().updateMemberAvatar(userId, data.avatar_id ?? '');
					}
				}
			},
			updateStatus: (status) => {
				set((state) => {
					if (!state.user) return state;
					return { user: { ...state.user, status } };
				});
			},

			deleteAccount: async (password) => {
				await apiDeleteAccount(password);
				disconnectWS();
				useChannelStore.getState().resetChannels();
				set({ user: null, relationships: [], incomingRequests: [] });
			},
		}),
		{
			name: 'auth',
			partialize: (s) => ({
				user: s.user ? { ...s.user, token: undefined } : null,
			}),
		},
	),
);
