// channels.slice.ts
import { create } from 'zustand';
import { apiListChannels, apiCreateChannel, apiGetOrCreateSavedChannel } from '@/api/client';
import type { Channel } from '@/types/api';
import { wsSendReadReceipt } from '@/ws';
import { seedMentions } from './mentions.store';
import { useAuthStore } from './auth.slice';
import { buildMessagePreview } from '@/utils/messagePreview';
import { saveChannelCache } from '@/lib/channel-cache';
import { laterIso, makeAnchor, type UnreadAnchor } from '@/domains/messages/utils/unread-divider';
import { applyChannelPrefs, applyPinOrder, type ChannelPrefs } from '@/domains/channels/utils/chat-prefs';

// Previews decrypt asynchronously after the list arrives, so the on-device copy is written a moment later to include them.
let cacheTimer: ReturnType<typeof setTimeout> | undefined;
function scheduleChannelCacheSave() {
	clearTimeout(cacheTimer);
	cacheTimer = setTimeout(() => {
		const userId = useAuthStore.getState().user?.id;
		if (userId) void saveChannelCache(userId, useChannelStore.getState().channels);
	}, 1500);
}

// Decrypts each channel's last-message ciphertext (returned by ListChannels)
// into a sidebar preview string. Fire-and-forget per channel so the list
// renders immediately and previews fill in as they decrypt, rather than
// blocking the whole channel list on every decrypt completing first.
function hydrateLastMessagePreviews(list: Channel[]) {
	const currentUserId = useAuthStore.getState().user?.id || '';
	for (const ch of list) {
		if (!ch.last_message_ciphertext || !ch.last_message_type || !ch.last_message_sender_id) {
			continue;
		}
		buildMessagePreview(
			ch,
			ch.last_message_sender_id,
			ch.last_message_type,
			ch.last_message_ciphertext,
			ch.last_message_nonce || '',
			currentUserId,
		)
			.then((preview) => useChannelStore.getState().setLastMessagePreview(ch.id, preview))
			.catch(() => {});
	}
}

export interface ChannelSlice {
	channels: Channel[];
	activeChannel: Channel | null;
	isChannelsLoading: boolean;
	/**
	 * The open chat's read marker as it was when it was opened (null when nothing was unread). Frozen while the chat
	 * stays open, replaced by the next open: the "New messages" divider is placed from it.
	 */
	unreadAnchor: UnreadAnchor | null;

	refreshChannels: () => Promise<void>;
	setActiveChannel: (ch: Channel | null) => void;
	createChannel: (
		name: string,
		memberIds: string[],
		isPrivate: boolean,
		description?: string,
		avatarId?: string,
	) => Promise<Channel>;
	/**
	 * Gets or creates the Saved Messages chat, makes sure it is in the list exactly once (a channel_key refresh
	 * of the same chat may arrive too) and returns it. Does not change the selection.
	 */
	ensureSavedChannel: () => Promise<Channel>;
	/** Same as ensureSavedChannel, then opens the chat. */
	openSavedMessages: () => Promise<Channel>;
	incrementUnread: (id: string) => void;
	/** The user read the chat up to `at` (a message server time): moves the local read marker forward, never back. */
	markChannelRead: (id: string, at?: string) => void;
	bumpLastMessage: (id: string, timestamp: string, preview?: string, messageId?: string) => void;
	setLastMessagePreview: (id: string, preview: string | undefined) => void;
	clearLastMessageIfCurrent: (id: string, messageId: string) => void;
	updateMemberStatus: (userId: string, status: string) => void;
	/** A bot's verified badge was switched on or off (the server sends `bot_verified`). */
	setMemberVerified: (userId: string, verified: boolean) => void;
	updateMemberAvatar: (userId: string, avatarId: string) => void;
	updateChannelSettings: (id: string, settings: Partial<{ name: string; is_private: boolean; description: string; avatar_id: string; members_can_pin: boolean; slow_mode_seconds: number }>) => void;
	removeChannel: (channelId: string) => void;
	/** Applies the account's mute / pin / archive state of one chat (from the server or optimistically). */
	setChannelPrefs: (prefs: ChannelPrefs) => void;
	/** Rewrites the positions of the pinned chats to the given order. */
	setPinOrder: (ids: string[]) => void;
	resetChannels: () => void;
}

// Guards against out-of-order responses: refreshChannels() can be triggered
// repeatedly in quick succession (e.g. two channel_key WS events close
// together). Without sequencing, whichever request happens to resolve LAST
// always wins, even if it was the older, now-stale one — silently reverting
// the channel list to outdated data. Each call captures the sequence number
// current when it started; a response is only applied if no newer call has
// started since.
let refreshSeq = 0;

export const useChannelStore = create<ChannelSlice>((set, get) => ({
	channels: [],
	activeChannel: null,
	isChannelsLoading: false,
	unreadAnchor: null,

	refreshChannels: async () => {
		const seq = ++refreshSeq;
		const hasChannels = useChannelStore.getState().channels.length > 0;
		if (!hasChannels) set({ isChannelsLoading: true });

		try {
			const list = await apiListChannels();
			if (seq !== refreshSeq) return; // A newer refresh has since started — drop this stale result.
			set((state) => {
				const active = state.activeChannel;
				let nextActive = active;
				if (active) {
					// Update the active channel object to reflect new members/metadata
					const updated = list.find((c) => c.id === active.id);
					if (updated) nextActive = updated;
					else nextActive = null; // Channel was deleted or user was removed
				}
				return { channels: list, activeChannel: nextActive };
			});
			hydrateLastMessagePreviews(list);
			scheduleChannelCacheSave();
		} catch (err) {
			console.error('Failed to refresh channels:', err);
		} finally {
			if (seq === refreshSeq || useChannelStore.getState().channels.length > 0) {
				set({ isChannelsLoading: false });
			}
		}
	},

	setActiveChannel: (ch) => {
		// Load the unread mentions before the read receipt resets the server's counter, for "jump to next mention".
		const unreadMentions = ch ? (get().channels.find((c) => c.id === ch.id)?.unread_mentions ?? 0) : 0;
		if (ch && unreadMentions > 0) void seedMentions(ch.id, unreadMentions);
		if (ch) wsSendReadReceipt(ch.id);
		set((state) => {
			const reopened = state.activeChannel?.id === ch?.id;
			if (reopened) {
				// If clicking already active channel, only update unread count if it's > 0
				const target = state.channels.find(c => c.id === ch?.id);
				if (!target || (target.unread_count || 0) === 0) return state;
			}

			// Read before the counters are reset below: the divider is placed from how things stood on opening.
			const anchor = !ch ? null : reopened ? state.unreadAnchor : makeAnchor(state.channels.find((c) => c.id === ch.id) ?? ch);
			const open = state.channels.find((c) => c.id === ch?.id);
			// The marker follows the server clock (the newest message time), not this device clock.
			const readNow = laterIso(open?.last_read_at, open?.last_message_at);

			return {
				activeChannel: ch,
				unreadAnchor: anchor,
				channels: ch 
					? state.channels.map((c) => (c.id === ch.id ? { ...c, unread_count: 0, ...(readNow ? { last_read_at: readNow } : {}) } : c))
					: state.channels,
			};
		});
	},

	markChannelRead: (id, at) => {
		set((state) => ({
			channels: state.channels.map((c) => (c.id === id ? { ...c, last_read_at: laterIso(c.last_read_at, at) ?? c.last_read_at } : c)),
		}));
	},

	incrementUnread: (id) => {
		set((state) => ({
			channels: state.channels.map((c) =>
				c.id === id ? { ...c, unread_count: (c.unread_count || 0) + 1 } : c,
			),
		}));
	},

	bumpLastMessage: (id, timestamp, preview, messageId) => {
		set((state) => ({
			channels: state.channels.map((c) =>
				c.id === id
					? {
							...c,
							last_message_at: timestamp,
							...(preview !== undefined ? { last_message_preview: preview } : {}),
							...(messageId !== undefined ? { last_message_id: messageId } : {}),
						}
					: c,
			),
		}));
	},

	setLastMessagePreview: (id, preview) => {
		set((state) => ({
			channels: state.channels.map((c) =>
				c.id === id ? { ...c, last_message_preview: preview } : c,
			),
		}));
	},

	// Clears the stored preview only if the deleted/otherwise-invalidated
	// message was actually the channel's current last message — avoids
	// wiping a still-valid preview when an older message elsewhere is deleted.
	clearLastMessageIfCurrent: (id, messageId) => {
		set((state) => ({
			channels: state.channels.map((c) =>
				c.id === id && c.last_message_id === messageId
					? { ...c, last_message_preview: undefined }
					: c,
			),
		}));
	},

	createChannel: async (name, memberIds, isPrivate, description, avatarId) => {
		const ch = await apiCreateChannel(name, memberIds, isPrivate, description, avatarId);
		set((s) => {
			const exists = s.channels.some((c) => c.id === ch.id);
			if (exists) return s;
			return { channels: [ch, ...s.channels] };
		});
		return ch;
	},
	ensureSavedChannel: async () => {
		const existing = get().channels.find((c) => c.kind === 'saved');
		if (existing) return existing;
		const ch = await apiGetOrCreateSavedChannel();
		let result = ch;
		set((s) => {
			const known = s.channels.find((c) => c.id === ch.id);
			if (known) {
				result = known;
				return s;
			}
			return { channels: [ch, ...s.channels] };
		});
		return result;
	},

	openSavedMessages: async () => {
		const ch = await get().ensureSavedChannel();
		get().setActiveChannel(ch);
		return ch;
	},

	updateMemberStatus: (userId, status) => {
		set((state) => {
			const updatedChannels = state.channels.map((c) => {
				if (c.members?.includes(userId)) {
					return {
						...c,
						member_statuses: {
							...(c.member_statuses || {}),
							[userId]: status,
						},
					};
				}
				return c;
			});

			const updatedActiveChannel =
				state.activeChannel && state.activeChannel.members?.includes(userId)
					? {
							...state.activeChannel,
							member_statuses: {
								...(state.activeChannel.member_statuses || {}),
								[userId]: status,
							},
						}
					: state.activeChannel;

			return {
				channels: updatedChannels,
				activeChannel: updatedActiveChannel,
			};
		});
	},

	setMemberVerified: (userId, verified) => {
		const apply = (c: Channel): Channel =>
			c.members?.includes(userId) ? { ...c, member_verified: { ...(c.member_verified || {}), [userId]: verified } } : c;
		set((state) => ({
			channels: state.channels.map(apply),
			activeChannel: state.activeChannel ? apply(state.activeChannel) : state.activeChannel,
		}));
	},

	updateMemberAvatar: (userId, avatarId) => {
		set((state) => {
			const updatedChannels = state.channels.map((c) => {
				if (c.members?.includes(userId)) {
					return {
						...c,
						member_avatars: {
							...(c.member_avatars || {}),
							[userId]: avatarId,
						},
					};
				}
				return c;
			});

			const updatedActiveChannel =
				state.activeChannel && state.activeChannel.members?.includes(userId)
					? {
							...state.activeChannel,
							member_avatars: {
								...(state.activeChannel.member_avatars || {}),
								[userId]: avatarId,
							},
						}
					: state.activeChannel;

			return {
				channels: updatedChannels,
				activeChannel: updatedActiveChannel,
			};
		});
	},

	updateChannelSettings: (id, settings) => {
		set((state) => {
			const update = (c: Channel) => (c.id === id ? { ...c, ...settings } : c);
			return {
				channels: state.channels.map(update),
				activeChannel: state.activeChannel ? update(state.activeChannel) : null,
			};
		});
	},

	removeChannel: (channelId: string) => {
		set((state) => ({
			channels: state.channels.filter((c) => c.id !== channelId),
			activeChannel: state.activeChannel?.id === channelId ? null : state.activeChannel,
		}));
	},

	setChannelPrefs: (prefs) => {
		set((state) => {
			const channels = applyChannelPrefs(state.channels, prefs);
			const active = state.activeChannel;
			return {
				channels,
				activeChannel: active ? (channels.find((c) => c.id === active.id) ?? active) : null,
			};
		});
		scheduleChannelCacheSave();
	},

	setPinOrder: (ids) => {
		set((state) => ({ channels: applyPinOrder(state.channels, ids) }));
		scheduleChannelCacheSave();
	},

	resetChannels: () => {
		set({ channels: [], activeChannel: null });
	},
}));
