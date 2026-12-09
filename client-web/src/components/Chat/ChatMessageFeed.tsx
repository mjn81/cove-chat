import { clearTextHighlight, highlightTextIn } from '@/lib/dom-highlight';
import { FeedSkeleton } from './FeedSkeleton';
import { useTranslation } from 'react-i18next';
import { formatClockTime } from '@/utils/datetime';
import { useRef, useMemo, memo, useEffect, useState, useCallback } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { reverseElementScroll } from '@/lib/reverse-scroll';
import { IconArrowDown, IconArrowUp, IconChevronDown, IconPin } from '@cove/icons';
import type { PinEvent } from '@/domains/pins/utils/pins';
import { type Message, type Channel } from '@/types/api';
import { MessageItem } from './MessageItem';
import { buildFeedItems } from '@/domains/messages/utils/feed-items';
import { findFirstUnread, hasUnread } from '@/domains/messages/utils/unread-divider';
import { computeSeen, seenEnabled, stabilizeSeen, type SeenInfo, type SeenReads } from '@/domains/messages/utils/seen';
import { useRowChannel } from '@/domains/messages/hooks/use-row-channel';
import { useSeenStore } from '@/store/seenStore';
import { useSeenReads } from '@/domains/messages/hooks/use-seen-reads';
import { OverlayScrollbar } from '@/components/ui/overlay-scrollbar';
import { Avatar, SavedAvatar } from '../Avatar';
import { ChannelWelcomeDoodle } from '@/components/doodles';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { getChannelDisplayName, useAppStore, useAuthStore, useChannelStore } from '@/store/store';

// In flex-col-reverse, scrollTop is 0 exactly at the bottom (newest message).
const AT_BOTTOM_THRESHOLD = 100;

/** Stable empty read map, so the store selector does not return a new object on every render. */
const NO_READS: SeenReads = {};

interface ChatMessageFeedProps {
	messages: (Message & { text?: string })[];
	channel: Channel;
	onReply?: (msg: Message & { text?: string }) => void;
	onForward?: (msg: Message & { text?: string }) => void;
	fetchNextPage?: () => void;
	hasNextPage?: boolean;
	isFetchingNextPage?: boolean;
	/** The first page of history has arrived, so an empty feed really is empty. */
	historyLoaded?: boolean;
	/** The history has been fetched from the server since the chat opened (not only read from the on-device cache). */
	historyFresh?: boolean;
	/** Scroll to this message (loading older pages until it is there); `n` lets the same message be asked for twice. */
	jumpTo?: { id: string; n: number } | null;
	/** The in-chat search match the user is on; stays highlighted while the search is open. */
	searchHighlightId?: string | null;
	/** The search text: highlighted inside the message at `searchHighlightId`. */
	searchTerm?: string;
	/** The jump finished: `found` is false when the message is not in this chat's history any more. */
	onJumpDone?: (found: boolean) => void;
	/** "X pinned a message" lines drawn among the messages (not stored messages: see domains/pins). */
	pinEvents?: PinEvent[];
	/** Tapping a pin line jumps to the pinned message. */
	onJumpToMessage?: (messageId: string) => void;
}

export const ChatMessageFeed = memo(
	({
		messages,
		channel,
		onReply,
		onForward,
		fetchNextPage,
		hasNextPage,
		isFetchingNextPage,
		historyLoaded,
		historyFresh,
		jumpTo,
		searchHighlightId,
		searchTerm = '',
		onJumpDone,
		pinEvents,
		onJumpToMessage,
	}: ChatMessageFeedProps) => {
		const { t } = useTranslation();
		const messageLayout = useAppStore((s) => s.messageLayout);
		const feedRef = useRef<HTMLDivElement>(null);
		const dayLabels = useMemo(
			() => ({ today: t('chat.today'), yesterday: t('chat.yesterday') }),
			[t],
		);

		const isSaved = isSavedChannel(channel);
		// Nothing to show yet: the first page is still on its way (not an empty chat).
		const loadingHistory = historyLoaded === false && messages.length === 0;
		const user = useAuthStore((state) => state.user);

		// "New messages" divider: placed from the read marker the chat had when it was opened.
		const storedAnchor = useChannelStore((s) => s.unreadAnchor);
		const anchor = hasUnread(storedAnchor, channel.id) ? storedAnchor : null;
		const firstUnread = useMemo(
			() => (anchor && user ? findFirstUnread(messages, anchor.lastReadAt, user.id, Boolean(hasNextPage)) : null),
			[anchor, user, messages, hasNextPage],
		);
		const unreadDivider = useMemo(
			() => (anchor && firstUnread?.id ? { beforeId: firstUnread.id, count: anchor.count } : null),
			[anchor, firstUnread],
		);

		const renderedItems = useMemo(
			() =>
				buildFeedItems(
					messages,
					Boolean(hasNextPage),
					dayLabels,
					isSaved && Boolean(historyLoaded),
					unreadDivider,
					pinEvents,
				),
			[messages, hasNextPage, dayLabels, isSaved, historyLoaded, unreadDivider, pinEvents],
		);

		// "Sent" / "Seen" ticks on the user's own messages (direct messages and small groups only).
		useSeenReads(channel);
		const seenOn = seenEnabled(channel, user?.send_read_receipts);
		const reads = useSeenStore((s) => s.reads[channel.id]) ?? NO_READS;
		// Rows only see a new `seen` object when their own state changed (memo(MessageItem) relies on that).
		const previousSeen = useRef<Map<string, SeenInfo> | null>(null);
		const seenByMessage = useMemo(() => {
			const next = seenOn && user ? stabilizeSeen(previousSeen.current, computeSeen(messages, user.id, reads)) : null;
			previousSeen.current = next;
			return next;
		}, [seenOn, user, messages, reads]);
		// Rows get the channel without its volatile preview/counter fields, so a new message does not re-render all of them.
		const rowChannel = useRowChannel(channel);
		// Reply quotes are looked up by id instead of scanning the whole list once per visible row.
		const messagesRef = useRef(messages);
		messagesRef.current = messages;
		const getReportContext = useCallback(() => messagesRef.current, []);
		const messagesById = useMemo(() => new Map(messages.map((m) => [m.id, m])), [messages]);

		const isDM = isDirectMessage(channel);
		const displayName = getChannelDisplayName(channel, user?.id || '');

		const [isAtBottom, setIsAtBottom] = useState(true);

		const scrollToBottom = useCallback(() => {
			feedRef.current?.scrollTo({ top: 0, behavior: 'smooth' });
		}, []);

		const virtualizer = useVirtualizer({
			count: renderedItems.length,
			getScrollElement: () => feedRef.current,
			estimateSize: () => 80,
			getItemKey: (index) => renderedItems[index]?.id || `item-${index}`,
			overscan: 40,
			// The feed is flex-col-reverse: the default writer would clamp every scroll correction to the bottom.
			scrollToFn: reverseElementScroll,
			observeElementOffset: (instance, cb) => {
				const element = instance.scrollElement;
				if (!element) return;

				const handler = (isScrolling: boolean) => {
					// In flex-col-reverse, scrollTop is 0 at bottom and negative towards top.
					// We want the absolute distance from the bottom.
					const distance = Math.abs(element.scrollTop);
					cb(distance, isScrolling);
					setIsAtBottom(distance < AT_BOTTOM_THRESHOLD);
				};

				const onScroll = () => handler(true);
				element.addEventListener('scroll', onScroll, { passive: true });
				handler(false);
				return () => element.removeEventListener('scroll', onScroll);
			},
		});

		const virtualItems = virtualizer.getVirtualItems();
		const totalSize = virtualizer.getTotalSize();

		// Load more when reaching the top (end of our newest-first array)
		const loaderRef = useRef<HTMLDivElement>(null);
		useEffect(() => {
			if (!hasNextPage || isFetchingNextPage || !loaderRef.current) return;

			const observer = new IntersectionObserver(
				(entries) => {
					if (entries[0].isIntersecting) {
						fetchNextPage?.();
					}
				},
				{ threshold: 0.1, rootMargin: '400px' },
			);

			observer.observe(loaderRef.current);
			return () => observer.disconnect();
		}, [hasNextPage, isFetchingNextPage, fetchNextPage, renderedItems.length]);

		// Jump to a message picked from a search result or the Links tab, fetching older pages until it is loaded.
		const [highlightId, setHighlightId] = useState<string | null>(null);
		const jumpAttempts = useRef(0);
		useEffect(() => {
			if (!jumpTo) {
				jumpAttempts.current = 0;
				return;
			}
			const index = renderedItems.findIndex((i) => i.type === 'msg' && i.msg.id === jumpTo.id);
			if (index >= 0) {
				// Rows far from the viewport are only estimated until measured, so the position is corrected twice.
				const go = () => {
					const target = virtualizer.getOffsetForIndex(index, 'center');
					if (target && feedRef.current) feedRef.current.scrollTo({ top: -target[0], behavior: 'auto' });
				};
				go();
				window.setTimeout(go, 60);
				window.setTimeout(go, 300);
				setHighlightId(jumpTo.id);
				onJumpDone?.(true);
				return;
			}
			if (isFetchingNextPage) return;
			if (hasNextPage && jumpAttempts.current < 200) {
				jumpAttempts.current += 1;
				fetchNextPage?.();
				return;
			}
			onJumpDone?.(false);
			// eslint-disable-next-line react-hooks/exhaustive-deps
		}, [jumpTo, renderedItems, hasNextPage, isFetchingNextPage]);
		useEffect(() => {
			if (!highlightId) return;
			const timer = window.setTimeout(() => setHighlightId(null), 1800);
			return () => window.clearTimeout(timer);
		}, [highlightId]);

		// The matched words inside the message the search stepped to (the whole row is tinted separately).
		useEffect(() => {
			if (!searchHighlightId || !searchTerm.trim()) {
				clearTextHighlight();
				return;
			}
			const apply = () => {
				const row = feedRef.current?.querySelector(`[data-msg-id="${CSS.escape(searchHighlightId)}"]`);
				if (row) highlightTextIn(row, searchTerm);
			};
			apply();
			// The row may not be rendered yet (a long jump) or may still be settling; look again shortly.
			const timers = [window.setTimeout(apply, 120), window.setTimeout(apply, 400)];
			return () => {
				timers.forEach((id) => window.clearTimeout(id));
				clearTextHighlight();
			};
		}, [searchHighlightId, searchTerm, renderedItems]);

		// The chat opens on the divider instead of the bottom: older pages are loaded until the first unread message is
		// there, then the feed scrolls to it once. The next open starts again from the new read marker.
		const [placed, setPlaced] = useState(false);
		const placedFor = useRef<string | null>(null);
		const placeAttempts = useRef(0);
		const settleCancel = useRef<(() => void) | null>(null);
		const dividerIndex = useMemo(() => renderedItems.findIndex((i) => i.type === 'unread'), [renderedItems]);
		const scrollToDivider = useCallback(
			(behavior: ScrollBehavior) => {
				if (dividerIndex < 0) return;
				const go = () => {
					// Aligned to the top edge of the view, so the unread messages follow below it.
					const target = virtualizer.getOffsetForIndex(dividerIndex, 'end');
					if (target && feedRef.current) {
						// The feed's own bottom padding (the visual start of a reversed list) offsets every row by that much.
						const pad = parseFloat(getComputedStyle(feedRef.current).paddingBottom) || 0;
						feedRef.current.scrollTo({ top: -Math.max(0, target[0] + pad), behavior });
					}
				};
				go();
				if (behavior !== 'auto') {
					window.setTimeout(go, 60);
					window.setTimeout(go, 300);
					return;
				}
				// Rows are measured as they render, which keeps moving the target for a moment (a chat opened from cache
				// re-measures its refetched pages): hold the divider in place until the user scrolls or about a second passed.
				settleCancel.current?.();
				const el = feedRef.current;
				let frames = 0;
				let frame = 0;
				const stop = () => {
					window.cancelAnimationFrame(frame);
					el?.removeEventListener('wheel', stop);
					el?.removeEventListener('touchstart', stop);
					el?.removeEventListener('pointerdown', stop);
					window.removeEventListener('keydown', stop);
					settleCancel.current = null;
				};
				el?.addEventListener('wheel', stop, { passive: true });
				el?.addEventListener('touchstart', stop, { passive: true });
				el?.addEventListener('pointerdown', stop);
				window.addEventListener('keydown', stop);
				settleCancel.current = stop;
				const tick = () => {
					if (++frames > 60) return stop();
					go();
					frame = window.requestAnimationFrame(tick);
				};
				frame = window.requestAnimationFrame(tick);
			},
			[dividerIndex, virtualizer],
		);
		// Declared before the placing effect: on a chat switch both run in one commit and the later one wins.
		useEffect(() => {
			setPlaced(false);
			placedFor.current = null;
			placeAttempts.current = 0;
			settleCancel.current?.();
		}, [channel.id]);
		useEffect(() => () => settleCancel.current?.(), []);
		useEffect(() => {
			if (!anchor) {
				setPlaced(true);
				return;
			}
			const key = `${anchor.channelId}|${anchor.lastReadAt}|${anchor.count}`;
			if (placedFor.current === key) return;
			if (!historyFresh || !firstUnread) return;
			if (!firstUnread.settled) {
				if (!isFetchingNextPage && hasNextPage && placeAttempts.current < 200) {
					placeAttempts.current += 1;
					fetchNextPage?.();
				}
				return;
			}
			// The read marker says there are unread messages, but the divider row is not there yet: the refetched page is
			// decoded a moment after the query reports it fresh. Wait for it instead of settling on the bottom.
			if (dividerIndex < 0) return;
			placedFor.current = key;
			placeAttempts.current = 0;
			scrollToDivider('auto');
			setPlaced(true);
			// eslint-disable-next-line react-hooks/exhaustive-deps
		}, [anchor, historyFresh, firstUnread, isFetchingNextPage, hasNextPage, dividerIndex]);

		// The control for jumping to the first unread message shows while its divider is outside the view.
		const dividerRow = dividerIndex >= 0 ? virtualizer.measurementsCache[dividerIndex] : undefined;
		const viewOffset = virtualizer.scrollOffset ?? 0;
		const viewHeight = virtualizer.scrollRect?.height ?? 0;
		const dividerVisible = !!dividerRow && dividerRow.end > viewOffset && dividerRow.start < viewOffset + viewHeight;
		const dividerAbove = !!dividerRow && dividerRow.start >= viewOffset + viewHeight;
		const showUnreadPill = !!anchor && placed && !!dividerRow && !dividerVisible && !isFetchingNextPage;

		const startSpacerHeight = virtualItems[0]?.start || 0;
		const endSpacerHeight = totalSize - (virtualItems[virtualItems.length - 1]?.end || 0);

		return (
			<div className="flex-1 relative z-10 min-h-0">
			{loadingHistory && <FeedSkeleton />}
			<div
				className={`scrollbar-none absolute inset-0 overflow-y-auto overflow-x-hidden px-4 py-6 flex flex-col-reverse ${loadingHistory ? 'invisible' : ''}`}
				ref={feedRef}
				id="messages-feed"
				tabIndex={0}
				onKeyDown={(e) => {
					// Keyboard access to messages: the feed takes Tab focus, Up/Down moves between message rows, and the
					// Menu key or Shift+F10 on a row opens its action menu. Esc returns to the feed.
					const feed = e.currentTarget;
					const onFeed = e.target === feed;
					const onRow = (e.target as HTMLElement).hasAttribute?.('data-message-row');
					if (!onFeed && !onRow) return;
					if (e.key === 'Escape' && onRow) {
						feed.focus();
						return;
					}
					if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return;
					// DOM order is newest first (the list is column-reversed), so "up" on screen is the next row in the DOM.
					const rows = Array.from(feed.querySelectorAll<HTMLElement>('[data-message-row]'));
					if (rows.length === 0) return;
					const at = rows.indexOf(e.target as HTMLElement);
					const next = at < 0 ? 0 : at + (e.key === 'ArrowUp' ? 1 : -1);
					e.preventDefault();
					rows[Math.min(rows.length - 1, Math.max(0, next))].focus();
				}}
				style={{
					overflowAnchor: 'none',
					willChange: 'scroll-position',
					overscrollBehaviorY: 'contain',
					WebkitTransform: 'translateZ(0)',
					WebkitOverflowScrolling: 'touch'
				}}
			>
				{/* 1. Bottom Spacer (visually newest items) */}
				<div 
					style={{ 
						height: `${startSpacerHeight}px`,
						flexShrink: 0,
						overflowAnchor: 'none'
					}} 
				/>

				{/* 2. Visible Items */}
				{virtualItems.map((virtualRow) => {
					const item = renderedItems[virtualRow.index];
					if (!item) return null;

					if (item.type === 'header') {
						const otherId = isDM ? channel.members.find(m => m !== user?.id) || channel.id : '';
						return (
							<div
								key={virtualRow.key}
								data-index={virtualRow.index}
								ref={virtualizer.measureElement}
								data-chat-intro
								className="chat-clearing mx-4 mt-6 mb-8 w-fit max-w-[calc(100%-2rem)] px-6 py-8"
							>
								{isSaved ? (
									<div className="mb-4">
										<SavedAvatar size={64} />
									</div>
								) : isDM ? (
									<div className="mb-4">
										<Avatar
											userId={otherId} 
											avatarId={channel.member_avatars?.[otherId]} 
											size={80} 
										/>
									</div>
								) : (
									<div className="mb-4 w-44 max-w-full">
										<ChannelWelcomeDoodle surface="background" />
									</div>
								)}
								<h1 className="text-3xl font-bold mb-2">
									{isSaved ? t('savedMessages.emptyTitle') : isDM ? displayName : t('chat.welcome_channel', { name: displayName })}
								</h1>
								<p className="text-[color-mix(in_srgb,hsl(var(--muted-foreground)),hsl(var(--foreground))_35%)]">
									{isSaved
										? t('savedMessages.emptyHint')
										: isDM
											? t('chat.start_dm', { name: displayName })
											: t('chat.start_channel', { name: displayName })}
								</p>
							</div>
						);
					}

					if (item.type === 'unread') {
						return (
							<div
								key={virtualRow.key}
								data-index={virtualRow.index}
								ref={virtualizer.measureElement}
								className="w-full shrink-0 py-4"
							>
								<div
									role="separator"
									data-testid="unread-divider"
									className="flex items-center gap-3 select-none text-xs font-semibold text-link"
								>
									<div className="flex-1 border-t border-primary/40" />
									<span className={messageLayout === 'bubbles' ? 'rounded-full border border-border/40 bg-card/[var(--chat-pill-alpha,0.85)] px-3 py-0.5 backdrop-blur-sm' : 'px-1'}>
										{t('seen.new_messages', { count: item.count })}
									</span>
									<div className="flex-1 border-t border-primary/40" />
								</div>
							</div>
						);
					}

					return (
						<div
							key={virtualRow.key}
							data-index={virtualRow.index}
							data-msg-id={item.type === 'msg' ? item.msg.id : undefined}
							ref={virtualizer.measureElement}
							className={`w-full shrink-0 transition-colors duration-500 ${
								item.type === 'msg' && (item.msg.id === highlightId || item.msg.id === searchHighlightId) ? 'rounded-md bg-primary/15' : ''
							}`}
						>
							{item.type === 'date' ? (
								<div className="flex items-center justify-center my-6 relative select-none">
									{messageLayout !== 'bubbles' && (
										<div className="absolute inset-0 flex items-center">
											<div className="w-full border-t border-border/50"></div>
										</div>
									)}
									{/* On the chat gradient the pill is a translucent card, not the flat background colour. */}
									<div
										className={`relative flex justify-center items-center text-xs font-semibold px-3 py-0.5 rounded-full border ${
											messageLayout === 'bubbles'
												? 'bg-card/[var(--chat-pill-alpha,0.85)] text-foreground/70 border-border/40 backdrop-blur-sm'
												: 'text-muted-foreground bg-background border-border/50'
										}`}
									>
										<bdi>{item.label}</bdi>
									</div>
								</div>
							) : item.type === 'event' ? (
								<button
									type="button"
									onClick={() => onJumpToMessage?.(item.event.messageId)}
									className={`mx-auto my-2 flex max-w-full items-center justify-center gap-1.5 rounded-full ${messageLayout === 'bubbles' ? 'border border-border/40 bg-card/[var(--chat-pill-alpha,0.85)] backdrop-blur-sm' : 'bg-secondary/70'} px-3 py-1 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground`}
								>
									<IconPin size={12} className="shrink-0" />
									<span className="truncate">
										{t('chat.pins.event', { name: channel.member_names?.[item.event.actorId] ?? t('chat.unknown_user') })}
									</span>
								</button>
							) : (
								<MessageItem
									msg={item.msg}
									channel={rowChannel}
									grouped={item.grouped}
									last={item.last}
									layout={messageLayout}
									formatTime={formatClockTime}
									onReply={onReply}
									onForward={onForward}
									replyTarget={
										item.msg.reply_to_id
											? messagesById.get(item.msg.reply_to_id)
											: undefined
									}
									seen={seenByMessage?.get(item.msg.id)}
									getReportContext={getReportContext}
								/>
							)}
						</div>
					);
				})}

				{/* 3. Top Spacer (visually older items) */}
				<div 
					style={{ 
						height: `${endSpacerHeight}px`,
						flexShrink: 0,
						overflowAnchor: 'none'
					}} 
				/>

				{/* 4. Loader (visually at the very top) */}
				<div
					ref={loaderRef}
					className="flex justify-center py-4 h-[60px] items-center shrink-0"
					style={{ 
						display: hasNextPage ? 'flex' : 'none',
						overflowAnchor: 'none' 
					}}
				>
					{hasNextPage && <span className="spinner small" />}
				</div>
			</div>
			<OverlayScrollbar scrollRef={feedRef} reverse />

			{showUnreadPill && anchor && (
				<button
					type="button"
					onClick={() => scrollToDivider('smooth')}
					aria-label={t('seen.jump_unread')}
					title={t('seen.jump_unread')}
					data-testid="unread-pill"
					className="absolute top-3 start-1/2 z-20 -translate-x-1/2 flex h-8 items-center gap-1.5 rounded-full bg-primary px-3 text-xs font-semibold leading-none tabular-nums text-primary-foreground shadow-md transition hover:opacity-90 [font-variant-numeric:lining-nums_tabular-nums]"
				>
					{dividerAbove ? <IconArrowUp size={14} aria-hidden /> : <IconArrowDown size={14} aria-hidden />}
					{t('seen.new_short', { count: anchor.count })}
				</button>
			)}

			<button
				type="button"
				onClick={scrollToBottom}
				aria-label={t('chat.scroll_latest')}
				className={`absolute bottom-4 end-4 z-20 w-9 h-9 rounded-full bg-secondary border border-border shadow-md flex items-center justify-center text-foreground transition-all duration-200 hover:bg-accent ${
					isAtBottom
						? 'opacity-0 scale-90 pointer-events-none'
						: 'opacity-100 scale-100'
				}`}
			>
				<IconChevronDown size={18} />
			</button>
			</div>
		);
	},
);

ChatMessageFeed.displayName = 'ChatMessageFeed';
export default ChatMessageFeed;
