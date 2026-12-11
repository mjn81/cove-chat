import {
	Profiler,
	useEffect,
	useCallback,
	useState,
	useMemo,
	memo,
} from 'react';
import { useReportJump } from '@/domains/reports/store/report-jump.store';
import { logProfiler } from '@/utils/profiler';
import { useAudioPlaylist } from '@/domains/messages/hooks/use-audio-playlist';

import { useQueryClient } from '@tanstack/react-query';
import { useMessages } from '@/hooks/useMessages';
import type { Message, Channel } from '@/types/api';
import { onWS, decryptMessage, wsDeleteMessage, wsSendReadReceipt } from '@/ws';
import { toast } from 'sonner';
import { ConfirmModal } from '@/components/ConfirmModal';
import { isAdmin } from '@/utils/role';
import { useSelectionStore } from '@/domains/messages/store/selection.store';
import { selectionActions } from '@/domains/messages/utils/message-selection';
import { SelectionBar } from '@/domains/messages/components/selection-bar';

/** Stable empty selection, so the store selector does not return a new array on every render. */
const NO_IDS: string[] = [];
import { useAuthStore, useCryptoStore, useWhisperStore } from '@/store/store';
import { db } from '@/lib/db';
import { resolveOldestPending } from '@/utils/pendingMessages';
import { isDirectMessage } from '@/utils/channel';
import { ComposerNotice } from '@/domains/messages/components/composer-notice';
import { composerRestriction } from '@/domains/messages/utils/composer-restriction';
import { useTranslation } from 'react-i18next';

import { IconLock } from '@cove-suite/icons';
import { ChatTopbar } from './Chat/ChatTopbar';
import { ChatMessageFeed } from './Chat/ChatMessageFeed';
import { NextMentionButton } from '@/domains/messages/components/next-mention-button';
import { ChatInputArea } from '@/domains/messages/components/chat-input-area';
import { VoicePlayer } from './Chat/VoicePlayer';
import { PinnedBar } from '@/domains/pins/components/pinned-bar';
import { usePins } from '@/domains/pins/hooks/use-pins';
import { pinEvents } from '@/domains/pins/utils/pins';
import { ForwardModal } from './Chat/ForwardModal';
import { ChatBackgroundPattern } from './Chat/ChatBackgroundPattern';
import { useServerFeature } from '@/domains/system/hooks/use-server-feature';
import { WhisperChatArea } from '@/domains/whisper/components/whisper-chat-area';
import { VoiceCallStage } from './Voice/VoiceCallStage';
import { useVoiceStore } from '@/store/voiceStore';
import { hasTextBody } from '@/domains/messages/utils/message-types';
import { EmojiDock } from '@/domains/messages/components/emoji-dock';
import { ChatSearchPanel } from './Chat/ChatSearchPanel';
import { ChatSearchBar } from './Chat/ChatSearchBar';
import { useChatSearch } from '@/hooks/useChatSearch';
import { useFindShortcut } from '@/hooks/useFindShortcut';
import { useChatSearchSession } from '@/hooks/useChatSearchSession';
import { forgetIndexedMessage, updateIndexedMessage } from '@/lib/history-index-store';
import { deliveryNow, withLaterDelivery } from '@/domains/federation/utils/delivery';

interface ChatAreaProps {
	channel: Channel;
}

interface DecryptedMessage extends Message {
	text?: string;
}

const ChatArea = memo(({ channel }: ChatAreaProps) => {
	const { t } = useTranslation();
	const user = useAuthStore((state) => state.user);
	const queryClient = useQueryClient();
	// In-chat search: whether the bar is open, its text and filters, and whether the results list covers the chat.
	const {
		open: searchOpen,
		filters,
		listShown,
		focusTick: searchFocusTick,
		openSearch,
		closeSearch,
		changeFilters,
		hideList,
	} = useChatSearchSession(channel.id);
	// The message the chat should scroll to (picked from a search result or a link); `n` re-triggers the same one.
	const [jump, setJump] = useState<{ id: string; n: number } | null>(null);
	const requestJump = useCallback((id: string) => setJump((j) => ({ id, n: (j?.n ?? 0) + 1 })), []);
	const reportJump = useReportJump((s) => s.request);
	useEffect(() => {
		if (!reportJump || reportJump.channelId !== channel.id) return;
		requestJump(reportJump.messageId);
		useReportJump.getState().clear();
	}, [reportJump, channel.id, requestJump]);
	const search = useChatSearch(channel.id, filters, searchOpen);
	const searchPanelOpen = searchOpen && listShown && search.active;
	const stepSearch = useCallback(
		(direction: 1 | -1) => {
			const id = search.step(direction);
			if (!id) return;
			hideList();
			requestJump(id);
		},
		[search, requestJump, hideList],
	);
	// Ctrl/Cmd+F opens the in-chat search (and stops the desktop web view's own find bar).
	useFindShortcut(openSearch);

	const isWhisperModeActive = useWhisperStore((state) => state.isWhisperModeActive);
	const whisperPeerId = useWhisperStore((state) => state.whisperPeerId);
	const incomingInvite = useWhisperStore((state) => state.incomingInvite);
	const acceptInvite = useWhisperStore((state) => state.acceptInvite);
	const rejectInvite = useWhisperStore((state) => state.rejectInvite);
	const isConnecting = useWhisperStore((state) => state.isConnecting);

	const isDM = isDirectMessage(channel);
	const otherMemberId = isDM
		? channel.members?.find((m) => m !== user?.id) || channel.members?.[0]
		: undefined;
	const whisperEnabled = useServerFeature('whisper');
	const isWhisperActive = whisperEnabled && isDM && isWhisperModeActive && Boolean(otherMemberId && whisperPeerId === otherMemberId);
	const peerBlocked = useAuthStore((state) => Boolean(otherMemberId && state.relationships.some((r) => r.to_user_id === otherMemberId && r.type === 'blocked')));
	const restriction = composerRestriction(channel, peerBlocked);
	const hasIncomingInviteForPeer = Boolean(isDM && incomingInvite && otherMemberId && incomingInvite.initiatorId === otherMemberId);
	const isCallActiveInThisChannel = useVoiceStore(
		(state) => state.isActive && state.activeChannelId === channel.id,
	);


	const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isFetchedAfterMount, isError } = useMessages(channel.id);

	const messages = useMemo(() => {
		if (!data) return [];
		return data.pages.flat();
	}, [data]);

	// The "X pinned a message" lines come from the pin list (the same query the pinned bar reads).
	const { data: pins } = usePins(channel);
	const events = useMemo(() => pinEvents(pins ?? []), [pins]);

	// Voice notes and audio files in this chat become the player's playlist.
	useAudioPlaylist(channel, messages);

	// Send read receipt when opening channel
	useEffect(() => {
		wsSendReadReceipt(channel.id);
	}, [channel.id]);


	// Pre-populate query data from IndexedDB when channel changes
	useEffect(() => {
		const preloadFromDB = async () => {
			const cached = await db.getCachedMessages(channel.id);
			if (cached.length > 0) {
				queryClient.setQueryData(['messages', channel.id], (old: any) => {
					// Only set if we don't have fresh data yet
					if (old && old.pages && old.pages.length > 0) return old;
					const newestFirst = [...cached].reverse();
					return {
						pages: [newestFirst],
						pageParams: [undefined]
					};
				});
			}
		};
		preloadFromDB();
	}, [channel.id, queryClient]);

	// Decrypt and set a message via cache
	const addMessage = useCallback(
		async (msg: Message, notedBefore: number) => {
			// Avoid duplicates if we just fetched from REST
			const text = hasTextBody(msg.type) ? await decryptMessage(msg) : undefined;
			// Cached before anything else is awaited, so that a delivery update that arrived meanwhile is applied.
			const fullMsg = withLaterDelivery({ ...msg, text }, notedBefore);

			queryClient.setQueryData(
				['messages', channel.id],
				(old: any) => {
					if (!old || !old.pages) return { pages: [[fullMsg]], pageParams: [undefined] };
					for (const page of old.pages) {
						if (page.some((m: any) => m.id === msg.id)) return old;
					}
					const newPages = [...old.pages];
					newPages[0] = [fullMsg, ...newPages[0]];
					return { ...old, pages: newPages };
				},
			);

			// Save to IndexedDB
			await db.cacheMessages([fullMsg]);
		},
		[queryClient, channel.id],
	);

	// Subscribe to incoming messages for this channel
	useEffect(() => {
		const unsubMsg = onWS('message', (payload) => {
			const msg = payload as Message;
			if (msg.channel_id === channel.id) {
				// Read now, before anything asynchronous: an update that arrives later is newer than this event.
				const notedBefore = deliveryNow();
				if (msg.sender_id === user?.id) {
					resolveOldestPending(queryClient, channel.id);
				}
				addMessage(msg, notedBefore);
			}
		});

		const unsubUpdate = onWS('message_update', async (payload) => {
			const msg = payload as Message;
			if (msg.channel_id === channel.id) {
				const notedBefore = deliveryNow();
				const text =
					hasTextBody(msg.type) ? await decryptMessage(msg) : undefined;
				const fullMsg = withLaterDelivery({ ...msg, text }, notedBefore);

				queryClient.setQueryData(
					['messages', channel.id],
					(old: any) => {
						if (!old || !old.pages) return { pages: [[fullMsg]], pageParams: [undefined] };
						return {
							...old,
							// An edit carries no reactions: the message keeps the ones it has.
							pages: old.pages.map((page: any) => page.map((m: any) => (m.id === msg.id ? { ...fullMsg, reactions: m.reactions } : m)))
						};
					},
				);

				await db.cacheMessages([fullMsg]);
				if (text !== undefined && msg.type === 'text' && user?.id) void updateIndexedMessage(user.id, msg, text);
			}
		});

		const unsubDelete = onWS('message_delete', (payload: any) => {
			const { channel_id, message_id } = payload;
			if (channel_id === channel.id) {
				db.deleteMessage(message_id);
				if (user?.id) void forgetIndexedMessage(user.id, channel_id, message_id);
				queryClient.setQueryData(
					['messages', channel.id],
					(old: any) => {
						if (!old || !old.pages) return { pages: [], pageParams: [] };
						return {
							...old,
							pages: old.pages.map((page: any) => page.filter((m: any) => m.id !== message_id))
						};
					},
				);
			}
		});

		return () => {
			unsubMsg();
			unsubUpdate();
			unsubDelete();
		};
	}, [channel.id, addMessage, queryClient, user?.id]);

	// Invalidate messages if the channel key arrives late
	useEffect(() => {
		return onWS('channel_key', (payload: any) => {
			if (payload.channel_id === channel.id) {
				queryClient.invalidateQueries({ queryKey: ['messages', channel.id] });
			}
		});
	}, [channel.id, queryClient]);

	const channelKey = useCryptoStore((state) =>
		state.channelKeys.get(channel.id),
	);
	const [replyTo, setReplyTo] = useState<DecryptedMessage | null>(null);
	const [forwardMessages, setForwardMessages] = useState<DecryptedMessage[]>([]);
	const [confirmDelete, setConfirmDelete] = useState(false);

	// Multi-select: the ticked messages in reading order, and what the bar below may offer for them.
	const selectedIds = useSelectionStore((s) => (s.channelId === channel.id ? s.ids : NO_IDS));
	const clearSelection = useSelectionStore((s) => s.clear);
	const selectedMessages = useMemo(
		() =>
			messages
				.filter((m) => selectedIds.includes(m.id))
				.sort((a, b) => a.sent_at.localeCompare(b.sent_at)),
		[messages, selectedIds],
	);
	const actions = selectionActions(selectedMessages, user?.id ?? '', isAdmin(channel.user_role));

	// Escape leaves selection mode, and a selection never follows the user into another chat.
	useEffect(() => {
		if (selectedIds.length === 0) return;
		const onKey = (e: KeyboardEvent) => e.key === 'Escape' && clearSelection();
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	}, [selectedIds.length, clearSelection]);
	useEffect(() => clearSelection, [channel.id, clearSelection]);

	const copySelected = useCallback(async () => {
		try {
			await navigator.clipboard.writeText(selectedMessages.map((m) => m.text ?? '').join('\n'));
			toast.success(t('chat.copied'));
			clearSelection();
		} catch {
			// Clipboard can be unavailable (insecure context / denied permission); the selection stays so the user can retry.
		}
	}, [selectedMessages, clearSelection, t]);

	const handleReply = useCallback((msg: DecryptedMessage) => {
		setReplyTo(msg);
	}, []);

	const handleForward = useCallback((msg: DecryptedMessage) => {
		setForwardMessages([msg]);
	}, []);

	if (isWhisperActive) {
		return (
			<Profiler id="ChatArea" onRender={logProfiler}>
				<WhisperChatArea channel={channel} />
			</Profiler>
		);
	}

	return (
		<Profiler id="ChatArea" onRender={logProfiler}>
			<div className="flex h-full w-full overflow-hidden">
			<div className="flex flex-col h-full min-w-0 flex-1 bg-background relative overflow-hidden overscroll-none">
				<ChatBackgroundPattern />
				<ChatTopbar
					channel={channel}
					currentUserId={user?.id ?? ''}
					searchOpen={searchOpen}
					onSearchOpenChange={(open) => (open ? openSearch() : closeSearch())}
					searchBar={
						<ChatSearchBar
							channel={channel}
							filters={filters}
							onFiltersChange={changeFilters}
							total={search.results.length}
							position={search.position}
							active={search.active}
							scanning={search.scanning}
							onStep={stepSearch}
							onClose={closeSearch}
							focusTick={searchFocusTick}
						/>
					}
					onJumpToMessage={requestJump}
				/>
				{/* Integrated Discord Call Stage */}
				{isCallActiveInThisChannel && (
					<VoiceCallStage channel={channel} />
				)}
				{whisperEnabled && hasIncomingInviteForPeer && incomingInvite && (
					<div className="bg-secondary/40 border-b border-border px-4 py-2.5 flex items-center justify-between gap-3 text-xs z-10 animate-in fade-in slide-in-from-top-2 duration-150">
						<div className="flex items-center gap-2.5 min-w-0">
							<IconLock className="w-4 h-4 text-muted-foreground shrink-0" />
							<span className="text-muted-foreground truncate">
								<strong className="text-foreground font-medium">{incomingInvite.initiatorUsername}</strong> {t('whisper.invited_you')}
							</span>
						</div>
						<div className="flex items-center gap-2 shrink-0">
							<button
								type="button"
								onClick={() => acceptInvite(incomingInvite)}
								disabled={isConnecting}
								className="px-3.5 py-1 bg-foreground text-background font-medium rounded-lg hover:opacity-90 active:scale-98 transition text-xs cursor-pointer shadow-xs disabled:opacity-50"
							>
								{isConnecting ? t('chat.connecting') : t('chat.accept')}
							</button>
							<button
								type="button"
								onClick={() => rejectInvite(incomingInvite.sessionId)}
								disabled={isConnecting}
								className="px-3.5 py-1 bg-secondary hover:bg-secondary/80 text-muted-foreground hover:text-foreground font-medium rounded-lg active:scale-98 transition text-xs cursor-pointer disabled:opacity-50"
							>
								{t('chat.decline')}
							</button>
						</div>
					</div>
				)}
				<VoicePlayer />
					<PinnedBar key={channel.id} channel={channel} onJump={requestJump} />
				<div className="relative flex min-h-0 flex-1 flex-col">
				<ChatMessageFeed
					messages={messages}
					jumpTo={jump}
					searchHighlightId={searchOpen ? search.currentId : null}
					searchTerm={filters.query}
					onJumpDone={(found) => {
						setJump(null);
						if (!found) toast.error(t('chat_search.not_found'));
					}}
					channel={channel}
					pinEvents={events}
						onJumpToMessage={requestJump}
						onReply={handleReply}
					onForward={handleForward}
					fetchNextPage={fetchNextPage}
					hasNextPage={hasNextPage}
					isFetchingNextPage={isFetchingNextPage}
					historyLoaded={!!data || isError}
					historyFresh={isFetchedAfterMount}
				/>
				<NextMentionButton channelId={channel.id} onJump={requestJump} />
				{searchPanelOpen && (
					<ChatSearchPanel
						channel={channel}
						results={search.results}
						query={filters.query}
						active={search.active}
						scanning={search.scanning}
						complete={search.complete}
						failed={search.failed}
						onScanMore={search.scanMore}
						currentId={search.currentId}
						onJump={(id) => {
							// The list steps aside to show the chat at the message; the search bar stays for the next match.
							search.select(id);
							hideList();
							requestJump(id);
						}}
					/>
				)}
				</div>

				{selectedMessages.length > 0 ? (
					<SelectionBar
						count={selectedMessages.length}
						actions={actions}
						onClear={clearSelection}
						onReply={() => {
							setReplyTo(selectedMessages[0]);
							clearSelection();
						}}
						onCopy={copySelected}
						onForward={() => {
							setForwardMessages(selectedMessages);
							clearSelection();
						}}
						onDelete={() => setConfirmDelete(true)}
					/>
				) : restriction ? (
					<ComposerNotice reason={restriction} />
				) : (
					<ChatInputArea
						channel={channel}
						channelKey={channelKey ?? new Uint8Array(32)} // Fallback in case key isn't loaded
						replyTo={replyTo}
						onCancelReply={() => setReplyTo(null)}
						messages={messages}
					/>
				)}

				{forwardMessages.length > 0 && (
				<ForwardModal messages={forwardMessages} onClose={() => setForwardMessages([])} />
			)}
			<ConfirmModal
				isOpen={confirmDelete}
				onClose={() => setConfirmDelete(false)}
				onConfirm={() => {
					selectedMessages.forEach((m) => wsDeleteMessage(channel.id, m.id));
					setConfirmDelete(false);
					clearSelection();
				}}
				title={t('chat.selection.delete_title', { count: selectedMessages.length })}
				message={t('chat.selection.delete_message')}
				confirmText={t('chat.selection.delete')}
				variant="danger"
			/>
			</div>
			<EmojiDock />
			</div>
		</Profiler>
	);
});

ChatArea.whyDidYouRender = true;
export default ChatArea;
