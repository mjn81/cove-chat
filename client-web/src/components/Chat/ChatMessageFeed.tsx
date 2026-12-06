import { useTranslation } from 'react-i18next';
import { formatClockTime } from '@/utils/datetime';
import { useRef, useMemo, memo, useEffect, useState, useCallback } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';
import { reverseElementScroll } from '@/lib/reverse-scroll';
import { ChevronDown, Pin } from 'lucide-react';
import type { PinEvent } from '@/domains/pins/utils/pins';
import { type Message, type Channel } from '@/types/api';
import { MessageItem } from './MessageItem';
import { buildFeedItems } from '@/domains/messages/utils/feed-items';
import { Avatar, SavedAvatar } from '../Avatar';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { getChannelDisplayName, useAuthStore } from '@/store/store';

// In flex-col-reverse, scrollTop is 0 exactly at the bottom (newest message).
const AT_BOTTOM_THRESHOLD = 100;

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
	/** Scroll to this message (loading older pages until it is there); `n` lets the same message be asked for twice. */
	jumpTo?: { id: string; n: number } | null;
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
		jumpTo,
		onJumpDone,
		pinEvents,
		onJumpToMessage,
	}: ChatMessageFeedProps) => {
		const { t } = useTranslation();
		const feedRef = useRef<HTMLDivElement>(null);
		const dayLabels = useMemo(
			() => ({ today: t('chat.today'), yesterday: t('chat.yesterday') }),
			[t],
		);

		const isSaved = isSavedChannel(channel);
		const renderedItems = useMemo(
			() => buildFeedItems(messages, Boolean(hasNextPage), dayLabels, isSaved && Boolean(historyLoaded), pinEvents),
			[messages, hasNextPage, dayLabels, isSaved, historyLoaded, pinEvents],
		);
		// Reply quotes are looked up by id instead of scanning the whole list once per visible row.
		const messagesById = useMemo(() => new Map(messages.map((m) => [m.id, m])), [messages]);

		const user = useAuthStore((state) => state.user);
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

		const startSpacerHeight = virtualItems[0]?.start || 0;
		const endSpacerHeight = totalSize - (virtualItems[virtualItems.length - 1]?.end || 0);

		return (
			<div className="flex-1 relative z-10 min-h-0">
			<div
				className="absolute inset-0 overflow-y-auto overflow-x-hidden px-4 py-6 flex flex-col-reverse"
				ref={feedRef}
				id="messages-feed"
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
								className="py-12 px-4 mb-8 border-b border-border/50"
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
									<div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mb-4">
										<span className="text-3xl text-primary font-bold">#</span>
									</div>
								)}
								<h1 className="text-3xl font-bold mb-2">
									{isSaved ? t('savedMessages.emptyTitle') : isDM ? displayName : t('chat.welcome_channel', { name: displayName })}
								</h1>
								<p className="text-muted-foreground">
									{isSaved
										? t('savedMessages.emptyHint')
										: isDM
											? t('chat.start_dm', { name: displayName })
											: t('chat.start_channel', { name: displayName })}
								</p>
							</div>
						);
					}

					return (
						<div
							key={virtualRow.key}
							data-index={virtualRow.index}
							ref={virtualizer.measureElement}
							className={`w-full shrink-0 transition-colors duration-500 ${
								item.type === 'msg' && item.msg.id === highlightId ? 'rounded-md bg-primary/15' : ''
							}`}
						>
							{item.type === 'date' ? (
								<div className="flex items-center justify-center my-6 relative select-none">
									<div className="absolute inset-0 flex items-center">
										<div className="w-full border-t border-border/50"></div>
									</div>
									<div className="relative flex justify-center items-center text-xs font-semibold text-muted-foreground bg-background px-3 py-0.5 rounded-full border border-border/50">
										{item.label}
									</div>
								</div>
							) : item.type === 'event' ? (
								<button
									type="button"
									onClick={() => onJumpToMessage?.(item.event.messageId)}
									className="mx-auto my-2 flex max-w-full items-center justify-center gap-1.5 rounded-full bg-secondary/70 px-3 py-1 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
								>
									<Pin size={12} className="shrink-0" />
									<span className="truncate">
										{t('chat.pins.event', { name: channel.member_names?.[item.event.actorId] ?? t('chat.unknown_user') })}
									</span>
								</button>
							) : (
								<MessageItem
									msg={item.msg}
									channel={channel}
									grouped={item.grouped}
									formatTime={formatClockTime}
									onReply={onReply}
									onForward={onForward}
									replyTarget={
										item.msg.reply_to_id
											? messagesById.get(item.msg.reply_to_id)
											: undefined
									}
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
				<ChevronDown size={18} />
			</button>
			</div>
		);
	},
);

ChatMessageFeed.displayName = 'ChatMessageFeed';
export default ChatMessageFeed;
