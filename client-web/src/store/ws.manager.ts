// ws.manager.ts
import { wsConnect, wsDisconnect, wsWake, onWS, wsSendReadReceipt, decryptMessage } from '@/ws';
import { useChannelStore, useAuthStore, getChannelDisplayName } from './store';
import { planMessageNotification } from '@/domains/desktop/utils/notify-decision';
import { shouldNotifyForChannel } from '@/domains/channels/utils/chat-prefs';
import { mentionKindFor, shouldNotifyMention } from '@/domains/messages/utils/mention-meta';
import { useMentionStore } from './mentions.store';
import { useWindowVisibilityStore } from '@/domains/desktop/store/window-visibility.store';
import { senderFrom } from '@/domains/desktop/utils/sender-avatar';
import { CALL_RING_PATH, playNotificationSound, showBrowserNotification } from '@/utils/notifications';
import { callRinger } from '@/lib/ringtone';
import i18n from '@/i18n';
import { toast } from 'sonner';
import { applyDelivery, noteDelivery, type DeliveryUpdate } from '@/domains/federation/utils/delivery';
import { federationSendErrorKey } from '@/domains/federation/utils/federation';
import type { Message } from '@/types/api';
import { useAppStore } from './app.slice';
import { useVoiceStore } from './voiceStore';
import { buildMessagePreview } from '@/utils/messagePreview';
import { markNewestSendingFailed } from '@/utils/pendingMessages';
import { initWhisperListeners } from './whisperStore';
import { applyHelloCapabilities } from '@/domains/system/utils/server-features';
import { useTypingStore } from './typingStore';
import { useSeenStore } from './seenStore';
import { isDirectMessage } from '@/utils/channel';
import { isAdmin } from '@/utils/role';
import { applyServerRoleChanged } from '@/domains/admin/lib/role-event';
import { botKeys } from '@/domains/bots/api/bots.api';
import type { BotKeyboard } from '@/domains/bots/types/bots.types';
import { fetchMessagePage } from '@/hooks/useMessages';
import { applyPollMe, applyPollUpdate, mapPollMessage, markPollClosed, pollErrorKey, type PollMe, type PollUpdate } from '@/domains/polls/utils/polls';
import { applyReactionToPages, reactionErrorKey, type ReactionUpdate } from '@/domains/reactions/utils/reactions';
import { mergeLatestPage } from '@/domains/messages/utils/catch-up';
import { applyPinUpdate, removePinOf, type DecryptedPin, type PinsUpdate } from '@/domains/pins/utils/pins';
import { pinsKey } from '@/domains/pins/hooks/use-pins';
import { useScheduledStore } from '@/domains/scheduled/store/scheduled.store';
import { handleDraftUpdate, loadDrafts, resetDrafts, type DraftUpdate } from '@/domains/drafts/draft-sync';
import { dropReasonKey, type ScheduledUpdate } from '@/domains/scheduled/utils/scheduled';
import { useSlowModeStore } from '@/domains/slow-mode/store/slow-mode.store';
import { deadlineAfterOwnMessage, deadlineAfterRefusal, formatCountdown } from '@/domains/slow-mode/utils/slow-mode';
import type { ReportItem } from '@/domains/reports/utils/reports';

let initialized = false;
let refreshTimeout: ReturnType<typeof setTimeout> | null = null;

function debouncedRefresh() {
	if (refreshTimeout) clearTimeout(refreshTimeout);
	refreshTimeout = setTimeout(() => {
		useChannelStore.getState().refreshChannels();
	}, 100);
}

let connectTime = 0;

// Re-attempts every locally "failed" message across all loaded channels once
// the socket comes back up — without this, a message that failed to send
// while offline just sits there forever needing a manual tap, which is what
// broke the "server is down" story from feeling recoverable.
function retryFailedMessages() {
	const queryClient = (window as any).queryClient;
	if (!queryClient) return;
	const queries = queryClient.getQueryCache().findAll({ queryKey: ['messages'] });
	for (const query of queries) {
		const data: any = query.state.data;
		if (!data?.pages) continue;
		for (const page of data.pages) {
			for (const msg of page) {
				if (msg.pending === 'failed' && typeof msg._retry === 'function' && !(msg.retry_not_before && msg.retry_not_before > performance.now())) {
					msg._retry();
				}
			}
		}
	}
}

// The server disconnects a client that falls too far behind, and any connection can drop: reload what was missed in
// the open chats. Chats that are not on screen reload when they are next shown.
function catchUpMessages() {
	void useChannelStore.getState().refreshChannels();
	const queryClient = (window as any).queryClient;
	if (!queryClient) return;
	for (const query of queryClient.getQueryCache().findAll({ queryKey: ['messages'], type: 'active' })) {
		const channelId = query.queryKey[1] as string;
		void fetchMessagePage(channelId)
			.then((latest) => {
				let gap = false;
				queryClient.setQueryData(query.queryKey, (old: any) => {
					if (!old?.pages) return old;
					const merged = mergeLatestPage<any>(old, latest);
					gap = merged === null;
					return merged ?? old;
				});
				if (gap) void queryClient.resetQueries({ queryKey: query.queryKey, exact: true });
			})
			.catch(() => {}); // Offline again: the next reconnect retries.
	}
}

export function initWebSocket() {
	if (initialized) return;
	initialized = true;

	initWhisperListeners();

	let dropped = false;
	onWS('open', () => {
		useAppStore.getState().setWsState('connected');
		if (dropped) catchUpMessages();
		dropped = false;
		// The pending scheduled messages (also after a reconnect, which catches up with changes made meanwhile).
		void useScheduledStore.getState().load();
		// The user's saved drafts (also after a reconnect, which catches up with changes made meanwhile).
		void loadDrafts();
		retryFailedMessages();
	});

	onWS('typing', (payload: unknown) => {
		const p = payload as { channel_id?: string; user_id?: string };
		if (p.channel_id && p.user_id && p.user_id !== useAuthStore.getState().user?.id) {
			useTypingStore.getState().note(p.channel_id, p.user_id);
		}
	});
	onWS('typing_stop', (payload: unknown) => {
		const p = payload as { channel_id?: string; user_id?: string };
		if (p.channel_id && p.user_id) useTypingStore.getState().clear(p.channel_id, p.user_id);
	});

	// Another member read a direct message or small group (shared only when both of you send read receipts).
	onWS('read_update', (payload: unknown) => {
		const p = payload as { channel_id?: string; user_id?: string; last_read_at?: string };
		if (p.channel_id && p.user_id && p.last_read_at && p.user_id !== useAuthStore.getState().user?.id) {
			useSeenStore.getState().note(p.channel_id, p.user_id, p.last_read_at);
		}
	});

	onWS('close', () => {
		useTypingStore.getState().reset();
		dropped = true;
		useAppStore.getState().setWsState('disconnected');
	});

	// The socket reconnects on its own with backoff, but that timer can be throttled in a background tab, a laptop
	// that slept comes back holding a connection that is already dead (nothing ever tells the page), and a network
	// that returned should not wait out the last delay. Whenever the user comes back, get live at once: no socket
	// reconnects immediately, and one that looks open is checked and replaced if it no longer answers.
	if (typeof window !== 'undefined') {
		const comeBack = () => {
			if (!useAuthStore.getState().user) return; // signed out: nothing to connect
			if (useAppStore.getState().wsState !== 'connected') connectWS();
			wsWake();
		};
		window.addEventListener('online', comeBack);
		window.addEventListener('focus', comeBack);
		window.addEventListener('pageshow', comeBack);
		document.addEventListener('visibilitychange', () => {
			if (document.visibilityState === 'visible') comeBack();
		});

		// Safety net: some environments never fire a clean close/error event (or fire 'online' unreliably), so look
		// periodically as a last resort; a dropped connection can never go unnoticed indefinitely.
		setInterval(() => {
			if (useAppStore.getState().wsState !== 'connected') comeBack();
		}, 15_000);
	}

	onWS('hello', (payload: unknown) => {
		applyHelloCapabilities((window as any).queryClient, payload);
	});

	onWS('channel_key', (payload: any) => {
		const { channel_id } = payload;
		const hasKey = useChannelStore.getState().channels.some(c => c.id === channel_id);
		
		// Only play sound if we didn't have the channel AND we are already connected for a while (avoiding login burst)
		const isLoginBurst = (Date.now() - connectTime) < 2000;
		if (!hasKey && !isLoginBurst) {
			playNotificationSound('new-group');
		}

		debouncedRefresh();
	});

	onWS('message', async (payload: unknown) => {
		const msg = payload as Message;
		const { activeChannel, incrementUnread, bumpLastMessage, channels } = useChannelStore.getState();
		const currentUserId = useAuthStore.getState().user?.id;
		// A message ends that person's typing.
		useTypingStore.getState().clear(msg.channel_id, msg.sender_id);
		// Slow mode: my own message (from any of my devices) starts the wait for the next one.
		if (msg.sender_id === currentUserId) {
			const next = deadlineAfterOwnMessage(performance.now(), channels.find((c) => c.id === msg.channel_id));
			if (next !== undefined) useSlowModeStore.getState().set(msg.channel_id, next);
		}

		// Bump conversation-list recency for every message, including our own
		// (sent from another session/device), so ordering stays Telegram-like.
		// Wait for the preview to build before bumping so that recency and
		// preview update in a single atomic dispatch (avoids animation stutter/flicker).
		const channelForPreview = channels.find((c) => c.id === msg.channel_id);
		if (channelForPreview) {
			try {
				const preview = await buildMessagePreview(
					channelForPreview,
					msg.sender_id,
					msg.type,
					msg.ciphertext,
					msg.nonce,
					currentUserId || '',
				);
				bumpLastMessage(msg.channel_id, msg.sent_at, preview, msg.id);
			} catch {
				bumpLastMessage(msg.channel_id, msg.sent_at, undefined, msg.id);
			}
		} else {
			bumpLastMessage(msg.channel_id, msg.sent_at, undefined, msg.id);
		}

		// If this channel is not in our channel list (e.g. was previously cleared/deleted by this user,
		// or user was newly added), refresh the channels list so it reappears.
		if (!channels.some((c) => c.id === msg.channel_id)) {
			debouncedRefresh();
		}

		// 1. NEVER increment unread for our own messages
		if (currentUserId && msg.sender_id === currentUserId) return;

		// 2. If viewing the channel, send read receipt. Otherwise, increment unread.
		const plan = planMessageNotification({
			activeChannelId: activeChannel?.id,
			messageChannelId: msg.channel_id,
			windowHidden: useWindowVisibilityStore.getState().hidden,
			pageVisible: document.visibilityState === 'visible',
			pageFocused: document.hasFocus(),
		});
		const mention = mentionKindFor(msg, currentUserId);
		if (plan.viewing) {
			// A mention that arrives in the open chat joins the "jump to next mention" list.
			if (mention !== 'none') useMentionStore.getState().add(msg.channel_id, [msg.id]);
			wsSendReadReceipt(msg.channel_id);
			useChannelStore.getState().markChannelRead(msg.channel_id, msg.sent_at);
		} else {
			incrementUnread(msg.channel_id);
			
			// A muted chat makes no sound and no popup (its unread count still grows, shown in grey).
			// A mention by name notifies anyway; @everyone / @here follow the mute unless the user turned that setting
			// on. The "@" badge itself comes from the server's unread_mentions through channel_prefs.
			const mutedNow = !shouldNotifyForChannel(channels.find((c) => c.id === msg.channel_id), false);
			const notify =
				mention === 'none'
					? !mutedNow
					: shouldNotifyMention(mention, mutedNow, useAppStore.getState().notifyEveryoneInMuted);

			// Play sound
			if (notify) playNotificationSound('message');
			
			// Show browser notification if tab is hidden/unfocused (or the window is hidden in the tray)
			if (notify && plan.showPopup) {
				const channel = channels.find(c => c.id === msg.channel_id);
				if (channel && currentUserId) {
					const senderName = channel.member_names?.[msg.sender_id] || 'Someone';
					const channelName = getChannelDisplayName(channel, currentUserId);
					const text = msg.type === 'text' ? await decryptMessage(msg) : `Sent a ${msg.type}`;
					const title =
						mention === 'none'
							? `${senderName} (#${channelName})`
							: i18n.t('chat.mentioned_you', { sender: senderName, chat: channelName });
					showBrowserNotification(title, text, {
						kind: 'message',
						channelId: msg.channel_id,
						subtitle: `#${channelName}`,
						sender: senderFrom(msg.sender_id, senderName, channel.member_avatars?.[msg.sender_id]),
					});
				}
			}
		}
	});

	onWS('presence', (payload: any) => {
		if (payload && payload.user_id && payload.status) {
			const { user, updateStatus } = useAuthStore.getState();
			
			// Update our own status if it changed
			if (user && payload.user_id === user.id) {
				updateStatus(payload.status);
			}
			
			// Update status in channel members list
			useChannelStore.getState().updateMemberStatus(payload.user_id, payload.status);
		}

		// Invalidate queries to refresh status in UI
		const queryClient = (window as any).queryClient;
		if (queryClient) {
			queryClient.invalidateQueries({ queryKey: ['channels'] });
			const activeChannelId = useChannelStore.getState().activeChannel?.id;
			if (activeChannelId) {
				queryClient.invalidateQueries({ queryKey: ['channels', activeChannelId, 'members'] });
			}
		}
	});

	// A server admin marked or unmarked a bot as verified: redraw its badge in every open chat and bot list.
	onWS('bot_verified', (payload: any) => {
		const { user_id, verified } = (payload ?? {}) as { user_id?: string; verified?: boolean };
		if (!user_id || typeof verified !== 'boolean') return;
		useChannelStore.getState().setMemberVerified(user_id, verified);
		void (window as any).queryClient?.invalidateQueries({ queryKey: botKeys.all });
	});

	// An admin listed or unlisted a server bot: profiles and search results change for everyone.
	onWS('bot_listed', (payload: any) => {
		const { user_id, listed } = (payload ?? {}) as { user_id?: string; listed?: boolean };
		if (!user_id || typeof listed !== 'boolean') return;
		const qc = (window as any).queryClient;
		void qc?.invalidateQueries({ queryKey: botKeys.all });
		void qc?.invalidateQueries({ queryKey: ['admin'] });
	});

	// The server owner or an admin changed this account's staff role: gate the admin panel and bot tools at once.
	onWS('server_role_changed', (payload: unknown) => {
		if (!applyServerRoleChanged(payload)) return;
		const qc = (window as any).queryClient;
		void qc?.invalidateQueries({ queryKey: ['admin'] });
		void qc?.invalidateQueries({ queryKey: botKeys.all });
	});

	// A bot set or removed its action menu: the composer of that channel swaps its input for the menu (or back).
	onWS('keyboard_update', (payload: any) => {
		const { channel_id, bot_id, keyboard } = (payload ?? {}) as { channel_id?: string; bot_id?: string; keyboard?: BotKeyboard | null };
		const queryClient = (window as any).queryClient;
		if (!queryClient || !channel_id || !bot_id) return;
		queryClient.setQueryData(botKeys.keyboards(channel_id), (old?: { items: BotKeyboard[] }) => {
			const others = (old?.items ?? []).filter((k) => k.bot_id !== bot_id);
			return { items: keyboard ? [...others, keyboard] : others };
		});
	});

	onWS('channel_update', (payload: any) => {
		const { type, channel_id, name, description, avatar_id, is_private, members_can_pin, slow_mode_seconds } = payload;
		// A bot was installed or removed: its commands and keyboard come or go with it.
		if (channel_id && (type === 'member_joined' || type === 'member_left')) {
			const qc = (window as any).queryClient;
			void qc?.invalidateQueries({ queryKey: botKeys.commands(channel_id) });
			void qc?.invalidateQueries({ queryKey: botKeys.channel(channel_id) });
			void qc?.invalidateQueries({ queryKey: botKeys.keyboards(channel_id) });
		}
		if (type === 'settings_updated' && channel_id) {
			useChannelStore.getState().updateChannelSettings(channel_id, {
				name,
				description,
				avatar_id,
				is_private,
				// Older servers do not send it: leave the setting alone then.
				...(typeof members_can_pin === 'boolean' ? { members_can_pin } : {}),
				...(typeof slow_mode_seconds === 'number' ? { slow_mode_seconds } : {}),
			});
		}
		if (type === 'invite_refused' && channel_id) {
			const channel = useChannelStore.getState().channels.find((c) => c.id === channel_id);
			if (channel && isAdmin(channel.user_role)) {
				toast.error(i18n.t('federation.invite_refused', { address: payload.address }));
			}
		}
		debouncedRefresh();
	});

	// The account's mute / pin / archive state changed (on this or another device, or a new message brought an
	// archived chat back): mirror it in the list.
	onWS('channel_prefs', (payload: any) => {
		if (payload?.channel_id) useChannelStore.getState().setChannelPrefs(payload);
	});

	onWS('channel_delete', (payload: any) => {
		const { channel_id } = payload || {};
		if (channel_id) {
			useChannelStore.getState().removeChannel(channel_id);
			const queryClient = (window as any).queryClient;
			if (queryClient) {
				queryClient.removeQueries({ queryKey: ['messages', channel_id] });
				queryClient.invalidateQueries({ queryKey: ['channels'] });
			}
			const voiceState = useVoiceStore.getState();
			if (voiceState.activeChannelId === channel_id && voiceState.isActive) {
				voiceState.leaveVoice();
			}
		}
	});

	// Keep the sidebar preview from going stale if the channel's current
	// last message gets edited or deleted while that channel isn't open
	// (ChatArea's own message_update/message_delete listeners only run for
	// the currently-open channel).
	onWS('message_update', async (payload: unknown) => {
		const msg = payload as Message;
		// An edited message that is pinned: the pinned bar and list show its new text (the list refetches the body).
		const queryClient = (window as any).queryClient;
		const pinned = queryClient?.getQueryData(pinsKey(msg.channel_id)) as DecryptedPin[] | undefined;
		if (pinned?.some((p) => p.message_id === msg.id)) {
			void queryClient.invalidateQueries({ queryKey: pinsKey(msg.channel_id) });
		}
		const { channels, bumpLastMessage } = useChannelStore.getState();
		const channel = channels.find((c) => c.id === msg.channel_id);
		if (!channel || channel.last_message_id !== msg.id) return;
		const currentUserId = useAuthStore.getState().user?.id;
		const preview = await buildMessagePreview(
			channel,
			msg.sender_id,
			msg.type,
			msg.ciphertext,
			msg.nonce,
			currentUserId || '',
		);
		bumpLastMessage(msg.channel_id, msg.sent_at, preview, msg.id);
	});

	// A message to another server was delivered, or given up on. Every loaded chat is updated, not just the open one;
	// one that is still decrypting its message gets the state when the message arrives (withLaterDelivery).
	onWS('message_delivery', (payload: unknown) => {
		const update = payload as DeliveryUpdate;
		const queryClient = (window as any).queryClient;
		if (!queryClient || !update?.channel_id) return;
		noteDelivery(update);
		queryClient.setQueryData(['messages', update.channel_id], (old: any) => applyDelivery(old, update));
	});

	// The server refused a message to another server; say why (the optimistic copy is marked failed separately).
	onWS('message_error', (payload: unknown) => {
		const code = (payload as { code?: string } | null)?.code;
		if (code === 'slow_mode') {
			// Held back by the channel's slow mode: say how long to wait and start the countdown on the send button.
			const p = payload as { channel_id?: string; retry_after_ms?: number };
			const deadline = deadlineAfterRefusal(performance.now(), p.retry_after_ms);
			if (p.channel_id) useSlowModeStore.getState().set(p.channel_id, deadline);
			// The optimistic copy would otherwise sit at "Sending…" until the timeout: fail it now, retry opens with the countdown.
			const queryClient = (window as any).queryClient;
			if (p.channel_id && queryClient) markNewestSendingFailed(queryClient, p.channel_id, deadline);
			toast.error(i18n.t('slowMode.refused', { time: formatCountdown((deadline - performance.now()) / 1000) }));
			return;
		}
		if (code === 'poll_unsupported' || code === 'poll_invalid') {
			toast.error(i18n.t(pollErrorKey(code)));
			return;
		}
		const key = federationSendErrorKey(code);
		if (key) toast.error(i18n.t(key));
	});

	// Someone reacted to a message, or took a reaction back. Every loaded chat is updated, not just the open one.
	onWS('reaction_update', (payload: unknown) => {
		const update = payload as ReactionUpdate;
		const queryClient = (window as any).queryClient;
		if (!queryClient || !update?.channel_id) return;
		const myId = useAuthStore.getState().user?.id;
		queryClient.setQueryData(['messages', update.channel_id], (old: any) => applyReactionToPages(old, update, myId));
	});

	// The server refused a reaction (a limit, an emoji it does not know, a chat that cannot take reactions).
	onWS('reaction_error', (payload: unknown) => {
		const code = (payload as { code?: string } | null)?.code;
		toast.error(i18n.t(reactionErrorKey(code)));
	});

	// A poll's tally changed (anyone voted, or it was closed). Every loaded chat is updated, not just the open one.
	onWS('poll_update', (payload: unknown) => {
		const u = payload as PollUpdate;
		const queryClient = (window as any).queryClient;
		if (!queryClient || !u?.channel_id) return;
		queryClient.setQueryData(['messages', u.channel_id], (old: any) => mapPollMessage(old, u.message_id, (m) => applyPollUpdate(m, u)));
	});

	// My own selection on a poll, sent to my devices only (an anonymous poll never announces who voted for what).
	onWS('poll_me', (payload: unknown) => {
		const me = payload as PollMe;
		const queryClient = (window as any).queryClient;
		if (!queryClient || !me?.channel_id) return;
		queryClient.setQueryData(['messages', me.channel_id], (old: any) => mapPollMessage(old, me.message_id, (m) => applyPollMe(m, me)));
	});

	// The server refused a vote or a close. A closed poll is marked closed; the chat is refetched so the tally and my
	// selection are the server's, undoing any optimistic vote.
	onWS('poll_error', (payload: unknown) => {
		const e = payload as { channel_id?: string; message_id?: string; code?: string } | null;
		toast.error(i18n.t(pollErrorKey(e?.code)));
		const queryClient = (window as any).queryClient;
		if (!queryClient || !e?.channel_id || !e.message_id) return;
		if (e.code === 'poll_closed') {
			queryClient.setQueryData(['messages', e.channel_id], (old: any) => mapPollMessage(old, e.message_id!, markPollClosed));
		}
		void queryClient.invalidateQueries({ queryKey: ['messages', e.channel_id] });
	});

	onWS('message_delete', (payload: any) => {
		const { channel_id, message_id } = payload || {};
		if (channel_id && message_id) {
			useChannelStore.getState().clearLastMessageIfCurrent(channel_id, message_id);
			// A deleted message is no longer pinned (the server dropped the pin with it).
			const queryClient = (window as any).queryClient;
			queryClient?.setQueryData(pinsKey(channel_id), (old?: DecryptedPin[]) => (old ? removePinOf(old, message_id) : old));
		}
	});

	// A message was pinned or unpinned. An unpin is applied to the cached list; a new pin refetches it, which also
	// brings the message body (decrypted) that the event does not carry.
	onWS('pins_update', (payload: unknown) => {
		const update = payload as PinsUpdate;
		const queryClient = (window as any).queryClient;
		if (!queryClient || !update?.channel_id || !update.message_id) return;
		if (update.pinned) {
			void queryClient.invalidateQueries({ queryKey: pinsKey(update.channel_id) });
			return;
		}
		queryClient.setQueryData(pinsKey(update.channel_id), (old?: DecryptedPin[]) =>
			old ? applyPinUpdate(old, update, () => null) : old,
		);
	});

	// One of the user's scheduled messages changed on any of their devices. A message that could not be sent is
	// reported once, on every device that is open.
	onWS('scheduled_update', (payload: unknown) => {
		const update = payload as ScheduledUpdate;
		if (!update?.id || !update.action) return;
		useScheduledStore.getState().apply(update);
		if (update.action === 'dropped') toast.error(i18n.t(dropReasonKey(update.reason)));
	});

	// The moderation queues (the server's for admins, a channel's for its admins) change: refresh the open ones.
	onWS('report_update', (payload: unknown) => {
		const p = payload as { action?: string; report?: ReportItem } | null;
		const qc = (window as any).queryClient;
		void qc?.invalidateQueries({ queryKey: ['reports'] });
		if (p?.action === 'created' && p.report) {
			toast.info(i18n.t('reports.queue.new_report'), { description: i18n.t(`reports.reasons.${p.report.reason}`) });
		}
	});
	// The user's draft of a chat changed on one of their devices (or here: the event is echoed to every connection).
	onWS('draft_update', (payload: unknown) => handleDraftUpdate(payload as DraftUpdate));

	onWS('relationship_update', () => {
		useAuthStore.getState().fetchRelationships();
		useAuthStore.getState().fetchIncomingRequests();
	});

	onWS('video_ready', (payload: any) => {
		const queryClient = (window as any).queryClient;
		if (queryClient && payload?.channel_id) {
			queryClient.invalidateQueries({ queryKey: ['messages', payload.channel_id] });
		}
	});

	useChannelStore.subscribe((state, prevState) => {
		if (state.channels !== prevState.channels && state.channels.length > 0) {
			const voiceStore = useVoiceStore.getState();
			for (const [chId, users] of Object.entries(voiceStore.participants)) {
				if (users && users.length > 0) {
					checkIncomingCall(chId, users);
				}
			}
		}
	});

	onWS('voice_update', (rawPayload: unknown) => {
		const payload = rawPayload as { channel_id?: string; users?: string[] };
		if (!payload?.channel_id) return;

		const users = Array.isArray(payload.users) ? payload.users : [];
		const store = useVoiceStore.getState();
		store.updateParticipants(payload.channel_id, users);

		if (users.length === 0) {
			store.resetHandledCall(payload.channel_id);
			if (store.incomingCall?.channelId === payload.channel_id) {
				store.dismissIncomingCall();
			}
			return;
		}

		checkIncomingCall(payload.channel_id, users);
	});
}

// The ring ends as soon as there is no incoming call any more: answered, declined, missed or cancelled.
useVoiceStore.subscribe((state) => {
	if (!state.incomingCall) callRinger.stop();
});

export function checkIncomingCall(channelId: string, users: string[]) {
	if (users.length === 0) return;
	const store = useVoiceStore.getState();
	const currentUser = useAuthStore.getState().user;
	const channels = useChannelStore.getState().channels;
	const channel = channels.find((c) => c.id === channelId);

	// If this is a direct message, check for incoming call
	if (channel && isDirectMessage(channel)) {
		const isUserInCall = store.isActive && store.activeChannelId === channelId;
		const isAlreadyHandled = store.handledCallChannels.has(channelId);
		const otherMemberId = channel.members.find((m) => m !== currentUser?.id);
		const callerId = users.find((id) => id !== currentUser?.id);

		if (!isUserInCall && !isAlreadyHandled && callerId && otherMemberId === callerId) {
			const callerName = channel.member_names?.[callerId] || 'Someone';
			const callerAvatar = channel.member_avatars?.[callerId];
			store.setIncomingCall({
				channelId: channel.id,
				callerId,
				callerUsername: callerName,
				callerAvatarId: callerAvatar,
				timestamp: Date.now(),
			});
			// Native notification (stays until acted on) plus a looping ring; both stop with the on-screen call card.
			showBrowserNotification(i18n.t('chat.notify_call_title'), i18n.t('chat.notify_call_body', { name: callerName }), {
				tag: 'cove-call',
				kind: 'call',
				channelId: channel.id,
				sender: senderFrom(callerId, callerName, callerAvatar),
				requireInteraction: true,
			});
			if (useAppStore.getState().enableNotificationSounds) callRinger.start(CALL_RING_PATH);
		}
	}
}

export function connectWS(token?: string) {
	connectTime = Date.now();
	useAppStore.getState().setWsState('connecting');
	initWebSocket(); // Register listeners FIRST
	wsConnect(token); // Then connect
}

export function disconnectWS() {
	wsDisconnect();
	useScheduledStore.getState().reset();
	useSlowModeStore.getState().reset();
	resetDrafts();
	useAppStore.getState().setWsState('disconnected');
}
