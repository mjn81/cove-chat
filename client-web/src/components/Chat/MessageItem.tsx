import { useState, useRef, useMemo, memo, useEffect, useCallback, type Key, type KeyboardEvent as ReactKeyboardEvent } from 'react';

import { useAuthStore } from '@/store/store';
import { Avatar } from '../Avatar';
import { type Message, type Channel } from '@/types/api';
import { FileBubble } from './FileBubble';
import { VideoMessageBubble } from './VideoMessageBubble';
import { usePinActions, useIsPinned } from '@/domains/pins/hooks/use-pins';
import { IconAlertCircle, IconBookmark, IconCheck, IconCheckCircle, IconCopy, IconCornerUpLeft, IconCornerUpRight, IconEdit, IconFlag, IconForward, IconLink, IconMore, IconPin, IconPinOff, IconReply, IconTrash } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';
import { wsEditMessage, wsDeleteMessage, wsSetReaction } from '@/ws';
import { toast } from 'sonner';
import { ReactionMorePicker } from '@/domains/reactions/components/reaction-picker';
import { MessageContextMenu, type MessageMenuAction } from '@/domains/messages/components/message-context-menu';
import { openMenuFromKeyboard } from '@/domains/messages/utils/message-menu-keys';
import { textDirection } from '@/utils/text-direction';
import { SwipeIndicator } from '@/domains/messages/components/swipe-indicator';
import { useSwipeGesture } from '@/domains/messages/hooks/use-swipe-gesture';
import { ReactionChips } from '@/domains/reactions/components/reaction-chips';
import { myReaction, reactionBlock, reactionErrorKey, reactionToggle } from '@/domains/reactions/utils/reactions';
import { RetryButton } from '@/domains/messages/components/retry-button';
import { JoinPreview } from './JoinPreview';
import { InviteMessage } from './InviteMessage';
import { UnknownMessage } from '@/domains/messages/components/unknown-message';
import { isKnownMessageType } from '@/domains/messages/utils/message-types';
import { mentionKindFor, mentionMetaFor } from '@/domains/messages/utils/mention-meta';
import { ConfirmModal } from '../ConfirmModal';
import { useSelectionStore } from '@/domains/messages/store/selection.store';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { MarkdownText } from '@/components/markdown-text';
import { FetchedLinkPreviewCard, LinkPreviewCard } from '@/domains/messages/components/link-preview-card';
import { stripMarkdown } from '@/lib/markdown';
import { UserProfileModal } from '../UserProfileModal';
import { ReportDialog } from '@/domains/reports/components/report-dialog';
import { canReportMessage } from '@/domains/reports/utils/reports';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { BigEmoji } from '@/domains/emoji/components/big-emoji';
import { StickerMessage } from '@/domains/stickers/components/sticker-message';
import { PollMessage } from '@/domains/polls/components/poll-message';
import { PackShareCard } from '@/domains/stickers/components/pack-share-card';
import { BotBadge } from '@/domains/bots/components/bot-badge';
import { useOpenProfileByUsername } from '@/domains/users/hooks/use-open-profile-by-username';
import { DeliveryStatus } from '@/domains/federation/components/delivery-status';
import { firstLink } from '@/lib/link-preview';
import { OwnStatus } from '@/domains/messages/components/seen-status';
import type { SeenInfo } from '@/domains/messages/utils/seen';
import { RemoteBadge } from '@/domains/federation/components/remote-badge';
import { otherServers } from '@/domains/federation/utils/federation';
import { BotMessage } from '@/domains/bots/components/bot-message';
import { parsePackShare } from '@/domains/stickers/utils/pack-share';
import { useEmojiMessageClass } from '@/domains/emoji/hooks/use-emoji-message-class';
import { useSaveMessage } from '@/domains/messages/hooks/use-save-message';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { senderHue } from '@/domains/messages/utils/sender-color';
import { BubbleTail } from './BubbleTail';
import { bubbleCorners } from './bubble-corners';
import { BubbleContext, type BubbleClaim } from '@/domains/messages/components/bubble-context';
import type { MessageLayout } from '@/store/app.slice';

/** The first line of a saved message: `↪ Saved from #channel · date`, then the saved text. */
const SAVED_ATTRIBUTION = /^↪ ([^\n]*)(?:\n([\s\S]*))?$/;

interface MessageItemProps {
	msg: Message & { text?: string };
	channel: Channel;
	grouped: boolean;
	formatTime: (iso: string) => string;
	onReply?: (msg: Message & { text?: string }) => void;
	onForward?: (msg: Message & { text?: string }) => void;
	replyTarget?: Message & { text?: string };
	/** Sent / seen state of this message when it is the user's own in a chat with "Seen" receipts. */
	seen?: SeenInfo;
	/** The chat's loaded messages, read only when someone reports a message (a getter keeps the row memoised). */
	getReportContext?: () => (Message & { text?: string })[];
/** Chat bubbles (own messages on the trailing side) or flat full-width rows. Rows when omitted. */
layout?: MessageLayout;
/** The newest message of its sender block: it gets the avatar and the bubble tail. */
last?: boolean;
}

export const MessageItem = memo(
	({
		msg,
		channel,
		grouped,
		formatTime,
		onReply,
		onForward,
		replyTarget,
		seen,
		getReportContext,
		layout = 'rows',
		last = true,
	}: MessageItemProps) => {
		const user = useAuthStore((state) => state.user);
		const seenName = useCallback((id: string) => channel.member_names?.[id] ?? id, [channel.member_names]);
		const { canSave, save } = useSaveMessage(channel);
		// Pin / Unpin for people the chat lets pin (hidden in a chat shared with another server).
		const { allowed: pinAllowed, setPin } = usePinActions(channel);
		const isPinned = useIsPinned(channel, msg.id);
		// Multi-select mode (Telegram style): once anything is selected, clicking a row ticks it instead of opening menus.
		const selected = useSelectionStore((s) => s.channelId === channel.id && s.ids.includes(msg.id));
		const selecting = useSelectionStore((s) => s.channelId === channel.id && s.ids.length > 0);
		const toggleSelect = useSelectionStore((s) => s.toggle);
		const [isEditing, setIsEditing] = useState(false);
		const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
		const [editValue, setEditValue] = useState(msg.text || '');
		const [showReport, setShowReport] = useState(false);
		// The full emoji picker opens where the context menu was (the "+" of its quick strip).
		const [picker, setPicker] = useState<{ x: number; y: number } | null>(null);
		const isOwn = user?.id === msg.sender_id;
		const packShareId = msg.type === 'text' ? parsePackShare(msg.text) : null;
		const emojiClass = useEmojiMessageClass(msg.type === 'text' ? msg.text : undefined);

		const isMobile = useMediaQuery('(max-width: 768px)');
		const bubble = layout === 'bubbles';
		const isDM = isDirectMessage(channel);
		// Set by a picture or video that fills the whole bubble (see bubble-context).
		const [claim, setClaim] = useState<BubbleClaim | null>(null);
		// The moving body and its revealed strip are painted by the swipe hook directly (no re-render per pointer move).
		const swipeBodyRef = useRef<HTMLDivElement>(null);
		const swipeStripRef = useRef<HTMLDivElement>(null);
		// Swipe left to reply, right to forward: touch, mouse and trackpad (pointer events).
		const { handlers: swipeHandlers } = useSwipeGesture({
				bodyRef: swipeBodyRef,
				stripRef: swipeStripRef,
			enabled: !selecting && !isEditing && !msg.pending,
			onCommit: (action) => (action === 'reply' ? onReply?.(msg) : onForward?.(msg)),
		});
		// What the menu was opened on: a link under the pointer, or text the user had selected in this message.
		const [menuTarget, setMenuTarget] = useState<{ link?: string; selection?: string }>({});
		const textareaRef = useRef<HTMLTextAreaElement>(null);

		// Sync editValue whenever the decrypted text is updated externally
		// (e.g. another edit arrives, or the message is first decrypted).
		// Guard with isEditing so we don't clobber live user input.
		useEffect(() => {
			if (!isEditing) {
				setEditValue(msg.text || '');
			}
		}, [msg.text, isEditing]);

		// Auto-resize the textarea whenever its content or visibility changes.
		useEffect(() => {
			const el = textareaRef.current;
			if (!el) return;
			el.style.height = 'auto';
			el.style.height = `${el.scrollHeight}px`;
		}, [editValue, isEditing]);

		useEffect(() => {
			const handler = (e: any) => {
				if (e.detail.messageId === msg.id) {
					setIsEditing(true);
					setEditValue(msg.text || '');
				}
			};
			window.addEventListener('edit-message', handler);
			return () => window.removeEventListener('edit-message', handler);
		}, [msg.id, msg.text]);

		const joinCode = useMemo(() => {
			if (!msg.text) return null;
			// Match /join/ followed by alphanumeric/dashes
			const match = msg.text.match(/\/join\/([a-zA-Z0-9-]+)/);
			return match ? match[1] : null;
		}, [msg.text]);

		const isMentioned = useMemo(() => {
			if (!user) return false;
			// The author's client names who is mentioned; older messages without that fall back to the text.
			if (mentionKindFor(msg, user.id) !== 'none') return true;
			if (msg.sender_id === user.id || msg.mentions || !msg.text) return false;
			return msg.text.includes(`@${user.username}`);
		}, [user, msg]);

		// Return focus to the main chat input after exiting edit mode.
		const focusChatInput = useCallback(() => {
			const chatInput = document.querySelector<HTMLElement>('[data-chat-input]');
			chatInput?.focus();
		}, []);

		const cancelEditing = useCallback(() => {
			setIsEditing(false);
			focusChatInput();
		}, [focusChatInput]);

		const handleEdit = async () => {
			if (!editValue.trim() || editValue === msg.text) {
				cancelEditing();
				return;
			}
			const ok = await wsEditMessage(channel.id, msg.id, editValue, mentionMetaFor(channel, user?.id, editValue));
			if (ok) {
				setIsEditing(false);
				focusChatInput();
			}
		};

		const handleDelete = async () => {
			wsDeleteMessage(channel.id, msg.id);
		};

		const { t } = useTranslation();
		// Reactions are not relayed to other servers yet, so a shared channel offers none.
		const canReact = otherServers(channel).length === 0;
		/** Toggles my reaction. The chip changes when the server's reaction_update arrives (no optimistic update). */
		const react = useCallback(
			(emoji: string) => {
				const action = reactionToggle(msg.reactions, emoji);
				const blocked = action === 'add' ? reactionBlock(msg.reactions, emoji) : null;
				if (blocked) {
					toast.error(t(reactionErrorKey(blocked)));
					return;
				}
				wsSetReaction(channel.id, msg.id, emoji, action === 'add');
			},
			[channel.id, msg.id, msg.reactions, t],
		);
		const [copied, setCopied] = useState(false);
		// Every name, tag and mention of this message opens the profile; names of people outside the chat are looked up.
		const profile = useOpenProfileByUsername(user?.domain);

		useEffect(() => {
			if (!copied) return;
			const id = setTimeout(() => setCopied(false), 1400);
			return () => clearTimeout(id);
		}, [copied]);

		const copy = useCallback(async (value: string | undefined) => {
			if (!value) return;
			try {
				await navigator.clipboard.writeText(value);
				setCopied(true);
			} catch {
				// Clipboard can be unavailable (insecure context / denied permission); nothing useful to show.
			}
		}, []);

		/** Remembers what the menu opened on, before it opens: a link under the pointer and any text selected in this message. */
		const rememberMenuTarget = useCallback((target: EventTarget | null) => {
			const link = (target as Element | null)?.closest?.('a[href]');
			const selection = window.getSelection?.()?.toString() ?? '';
			setMenuTarget({
				link: link ? (link.getAttribute('href') ?? '').replace(/^mailto:/, '') : undefined,
				selection: selection.trim() ? selection : undefined,
			});
		}, []);

		/** Resolves a typed @username to a channel member id (names are unique, compared case-insensitively). */
		const memberIdForMention = (username: string) =>
			Object.entries(channel.member_names ?? {}).find(([, name]) => name.toLowerCase() === username.toLowerCase())?.[0] ?? null;

		const openSender = () => profile.openId(msg.sender_id);
		const parentName = channel.member_bot_parents?.[msg.sender_id];
		const openParent = parentName ? () => void profile.open(parentName, memberIdForMention(parentName)) : undefined;
		const openReplyTarget = replyTarget ? () => profile.openId(replyTarget.sender_id) : undefined;

		/** Mentions open the member's profile; everything else (links, code, emphasis) comes from the Markdown renderer. */
		const renderMention = (value: string, key: Key) => {
			const word = value.substring(1).toLowerCase();
			const isMe =
				user?.username === value.substring(1) ||
				(word === 'everyone' && !!msg.mention_everyone) ||
				(word === 'here' && !!msg.mention_here);
			const open = () => void profile.open(value, memberIdForMention(value.substring(1)));
			return (
				<span
					key={key}
					role="button" dir="ltr"
					tabIndex={0}
					onClick={open}
					onKeyDown={(e) => {
						if (e.key === 'Enter') open();
					}}
					className={`[unicode-bidi:isolate] rounded-[3px] px-[2px] font-medium transition-colors cursor-pointer ${
						isMe
							? 'bg-primary/20 text-link hover:bg-primary hover:text-primary-foreground'
							: 'text-link hover:underline'
					}`}
				>
					{value}
				</span>
			);
		};

		// Plain runs: emoji and known :name: shortcodes become images, everything else is left as typed.
		const renderPlain = (value: string, key: Key) => <EmojiText key={key} text={value} />;

		// The Cove account writes curated Markdown (release notes, notices), so its messages render as documents
		// with lists and headings; everything a person types stays chat markdown. Parsing stays memoized per text
		// in MarkdownText, so this costs nothing on the message-list render path.
		const renderText = (text: string, mode: 'chat' | 'document' = channel.member_system?.[msg.sender_id] ? 'document' : 'chat') => (
			<MarkdownText text={text} mode={mode} renderPlain={renderPlain} renderMention={renderMention} />
		);

		// A message saved to Saved Messages starts with a one-line attribution (see saved-attribution.ts). The arrow
		// in it would be drawn as a colour emoji, so the line is shown as a quiet header with a proper icon.
		const renderBody = (text: string) => {
			const m = isSavedChannel(channel) ? SAVED_ATTRIBUTION.exec(text) : null;
			if (!m) return renderText(text);
			return (
				<>
					<span data-testid="saved-attribution" className="mb-0.5 flex items-center gap-1.5 text-xs text-muted-foreground">
						<IconCornerUpRight size={12} className="shrink-0" aria-hidden />
						<bdi className="min-w-0 truncate">{m[1]}</bdi>
					</span>
					{m[2] ? renderText(m[2]) : null}
				</>
			);
		};

		const canAct = !isEditing && !msg.pending && !selecting;
		const actions: MessageMenuAction[] = [];
		if (onReply) actions.push({ id: 'reply', label: t('chat.action_reply'), icon: <IconReply size={16} className="rtl:-scale-x-100" />, onSelect: () => onReply(msg) });
		if (onForward) actions.push({ id: 'forward', label: t('chat.menu.forward'), icon: <IconForward size={16} className="rtl:-scale-x-100" />, onSelect: () => onForward(msg) });
		if (msg.type === 'text' && msg.text) {
			actions.push({ id: 'copy', label: t('chat.menu.copy'), icon: <IconCopy size={16} />, onSelect: () => void copy(menuTarget.selection ?? msg.text) });
		}
		if (menuTarget.link) {
			const link = menuTarget.link;
			actions.push({ id: 'copy-link', label: t('chat.menu.copy_link'), icon: <IconLink size={16} />, onSelect: () => void copy(link) });
		}
		if (pinAllowed) {
			actions.push({
				id: 'pin',
				label: isPinned ? t('chat.pins.unpin') : t('chat.pins.pin'),
				icon: isPinned ? <IconPinOff size={16} /> : <IconPin size={16} />,
				onSelect: () => void setPin(msg.id, !isPinned),
			});
		}
		if (canSave(msg)) actions.push({ id: 'save', label: t('savedMessages.save'), icon: <IconBookmark size={16} />, onSelect: () => void save(msg) });
		if (isOwn && msg.type === 'text') {
			actions.push({
				id: 'edit',
				label: t('chat.action_edit'),
				icon: <IconEdit size={16} />,
				onSelect: () => {
					setEditValue(msg.text || '');
					setIsEditing(true);
				},
			});
		}
		actions.push({ id: 'select', label: t('chat.action_select'), icon: <IconCheckCircle size={16} />, onSelect: () => toggleSelect(channel.id, msg.id) });
		if (isOwn) actions.push({ id: 'delete', label: t('chat.action_delete'), icon: <IconTrash size={16} />, tone: 'danger', onSelect: () => setShowDeleteConfirm(true) });
		if (canReportMessage(msg, user?.id, channel)) {
			actions.push({ id: 'report', label: t('reports.report'), icon: <IconFlag size={16} />, tone: 'danger', onSelect: () => setShowReport(true) });
		}

		const hasText = msg.type === 'text';
		const bigEmoji = hasText && !isEditing && !packShareId && emojiClass.kind !== 'normal' && !!msg.text;
		/** Stickers and big emoji sit on the chat bare, without a bubble. */
		const bare = bubble && (msg.type === 'sticker' || bigEmoji);
			const bareBubble = bare || claim === 'bare';
		/** Text flows its own time at the end of the last line; everything else gets a footer row. */
		/** A link in the text gets a preview card below it: the time then goes to the row under the card, not up on the text line. */
		const hasLinkCard = hasText && !isEditing && (!!msg.preview || (!!msg.text && !!firstLink(msg.text)));
		const flowsMeta = hasText && !isEditing && !packShareId && !bigEmoji && !hasLinkCard;
		const showFooter = !flowsMeta && !claim && !isEditing;
		const hasReactions = !msg.pending && !!msg.reactions && msg.reactions.length > 0;
		/** With reactions, the time and ticks share their row (trailing end) instead of following the text. */
		const metaInReactions = bubble && hasReactions && !claim && (flowsMeta || showFooter);
		/** Telegram: own bubbles show the meta in the bubble's text colour at about 70%, incoming ones in the muted colour. */
		const metaTone = isOwn ? 'text-message-own-foreground/80 dark:text-message-own-foreground' : 'text-muted-foreground';
		/** Messages to another server show how far they got there; everything else shows sent / seen ticks. */
		const fedStatus = otherServers(channel).length > 0 && !!msg.delivery;
		const clock = <bdi dir="ltr">{formatTime(msg.sent_at)}</bdi>;
		const renderMeta = (tone: 'bubble' | 'overlay') => (
			<>
				{tone === 'bubble' && msg.edited_at && <span>{t('chat.edited')}</span>}
				{clock}
				{isOwn && fedStatus && !msg.pending && (
					<DeliveryStatus msg={msg} domain={otherServers(channel).join(', ')} inline={false} tone={tone} />
				)}
				{isOwn && !(fedStatus && !msg.pending) && <OwnStatus pending={msg.pending} seen={seen} nameOf={seenName} inline={false} tone={tone} />}
			</>
		);
		const senderName = channel.member_names?.[msg.sender_id] || msg.sender_id;
		const showName = bubble && !isOwn && !grouped && !isDM;
		const hasHeader = showName || !!msg.reply_to_id;
		const bubbleCtx = { time: <span className="flex items-center gap-1">{renderMeta('overlay')}</span>, claim: setClaim, hasHeader, own: isOwn };
		const replyName = replyTarget ? channel.member_names?.[replyTarget.sender_id] || replyTarget.sender_id : t('chat.unknown_user');
		const replySnippet = replyTarget
			? replyTarget.type === 'text'
				? <EmojiText text={stripMarkdown(replyTarget.text ?? '')} em={1.25} />
				: `[${replyTarget.type}]`
			: t('chat.reply_missing');
		const body = (
			<>
				{msg.type === 'text' && (
					<>
						{isEditing ? (
							<div className="mt-1">
								<div className="bg-secondary rounded-lg px-3 py-2 border border-primary/30">
									<textarea
										ref={textareaRef}
										autoFocus
										value={editValue}
										onChange={(e) => setEditValue(e.target.value)}
										onKeyDown={(e) => {
											if (e.key === 'Enter' && !e.shiftKey) {
												e.preventDefault();
												handleEdit();
											} else if (e.key === 'Escape') {
												cancelEditing();
											}
										}}
										className="w-full bg-transparent border-none outline-none text-[15px] resize-none overflow-hidden"
										rows={1}
									/>
								</div>
								<div className="flex gap-2 mt-1.5 text-[11px]">
									<span className="text-muted-foreground">
										{t('chat.edit_escape')}{' '}
										<span
											className="text-link hover:underline cursor-pointer"
											onClick={cancelEditing}
										>
											{t('chat.edit_cancel')}
										</span>
									</span>
									<span className="text-muted-foreground">•</span>
									<span className="text-muted-foreground">
										{t('chat.edit_enter')}{' '}
										<span
											className="text-link hover:underline cursor-pointer"
											onClick={handleEdit}
										>
											{t('chat.edit_save')}
										</span>
									</span>
								</div>
							</div>
						) : packShareId ? (
							<PackShareCard packId={packShareId} />
						) : emojiClass.kind !== 'normal' && msg.text ? (
							<div className={msg.pending ? 'opacity-60' : ''}>
								<BigEmoji text={msg.text} classification={emojiClass} />
							</div>
						) : (
							<div
								className={`relative align-ui-start text-[15px] ${bubble ? '' : 'text-foreground/90 flex-1'} leading-[22px] whitespace-pre-wrap break-words min-w-0 rounded-sm ${isMobile ? '' : 'select-text cursor-text [@media(pointer:coarse)]:select-none'} ${msg.pending ? 'opacity-60' : ''} ${copied ? 'animate-copy-flash' : ''}`}
								dir="auto"
								data-selectable={isMobile ? undefined : ''}
							>
								{copied && (
									<span
										role="status"
										className="animate-copy-pop pointer-events-none absolute -top-7 start-0 z-30 flex items-center gap-1 rounded-md border border-border bg-popover px-2 py-1 text-xs font-medium text-foreground"
									>
										<IconCheck size={12} className="text-success" />
										{t('chat.copied')}
									</span>
								)}
								{msg.text ? renderBody(msg.text) : t('chat.encrypted_placeholder')}
								{!bubble && msg.edited_at && (
									<span className="text-[10px] text-muted-foreground ms-1 inline-block select-none">
										{t('chat.edited')}
									</span>
								)}
								{/* The delivery tick sits at the end of the last text line, WhatsApp-style, instead of on its own row below. */}
								{bubble ? (
									hasReactions || hasLinkCard ? null : (
										<>
											{/* Trailing spacer: an invisible copy of the meta keeps the last line clear of it. */}
											<span aria-hidden="true" className="invisible ms-2 inline-flex select-none items-center gap-1 text-[11px] leading-none">{renderMeta('bubble')}</span>
											<span className={`absolute bottom-[3px] end-0 inline-flex select-none items-center gap-1 text-[11px] leading-none ${metaTone}`}>{renderMeta('bubble')}</span>
										</>
									)
								) : (
									<span className="swipe-fixed inline-block align-baseline">{isOwn && fedStatus && !msg.pending && (
									<DeliveryStatus msg={msg} domain={otherServers(channel).join(', ')} />
								)}
								{isOwn && !(fedStatus && !msg.pending) && <OwnStatus pending={msg.pending} seen={seen} nameOf={seenName} />}</span>
								)}
							</div>
						)}
						{msg.type === 'text' && msg.preview && !isEditing && (
							<LinkPreviewCard channelId={channel.id} blob={msg.preview} text={msg.text} />
						)}
						{msg.type === 'text' && !msg.preview && !isEditing && !msg.pending && msg.text && (
							<FetchedLinkPreviewCard text={msg.text} />
						)}
						{msg.pending === 'failed' && (
							<div className="flex items-center gap-1.5 text-[10px] text-destructive mt-0.5">
								<IconAlertCircle size={10} />
								<span>{t('chat.send_failed')}</span>
								<RetryButton onRetry={(msg as any)._retry} notBefore={msg.retry_not_before} />
							</div>
						)}
						{joinCode && !isEditing && <JoinPreview inviteCode={joinCode} />}
					</>
				)}
				{msg.type === 'invite' && <InviteMessage text={msg.text} />}
			{msg.type === 'sticker' && <StickerMessage text={msg.text} />}
				{msg.type === 'poll' && <PollMessage msg={msg} channel={channel} />}
				{msg.type === 'bot' && (
					<BotMessage
						text={msg.text}
						messageId={msg.id}
						channelId={channel.id}
						botId={msg.sender_id}
						botName={channel.member_names?.[msg.sender_id] ?? ''}
						pending={!!msg.pending}
					/>
				)}
				{!isKnownMessageType(msg.type) && <UnknownMessage />}
				{(msg.type === 'file' || msg.type === 'voice') && (
					<FileBubble msg={msg} />
				)}
				{msg.type === 'video' && (
					<VideoMessageBubble msg={msg} />
				)}
				{!msg.pending && msg.reactions && msg.reactions.length > 0 && (
<div className={claim === 'bleed' ? 'px-3.5 pb-2.5 pt-1' : ''}><ReactionChips reactions={msg.reactions} names={channel.member_names} onToggle={react} tone={bubble && isOwn ? 'own' : 'default'} trailing={metaInReactions ? <span className={`flex items-center gap-1 ${metaTone}`}>{renderMeta('bubble')}</span> : undefined} /></div>
)}
					{/* Text messages carry the tick inline (above); the block form is for bubbles without a text flow. */}
				{bubble ? (
						showFooter && !metaInReactions && (
							<div className={`mt-1 flex items-center justify-end gap-1 text-[11px] leading-none select-none ${bare ? 'text-muted-foreground' : metaTone}`}>{renderMeta('bubble')}</div>
						)
					) : (
						<div className="swipe-fixed">{isOwn && fedStatus && !msg.pending && msg.type !== 'text' && (
					<DeliveryStatus msg={msg} domain={otherServers(channel).join(', ')} inline={false} />
				)}
				{isOwn && !(fedStatus && !msg.pending) && msg.type !== 'text' && <OwnStatus pending={msg.pending} seen={seen} nameOf={seenName} inline={false} />}</div>
					)}
			</>
		);

		return (
			<MessageContextMenu
				actions={actions}
				disabled={!canAct}
				onOpen={rememberMenuTarget}
				seen={isOwn && seen && !msg.pending ? { info: seen, dm: isDM, nameOf: seenName, avatarOf: (id) => channel.member_avatars?.[id] } : undefined}
				react={canReact ? { current: myReaction(msg.reactions), onPick: react, onMore: (pt) => setPicker(pt) } : undefined}
			>
			<div
				data-message-row
				data-selecting={selecting ? '' : undefined}
				tabIndex={canAct ? -1 : undefined}
				onKeyDown={(e) => {
					if (canAct) openMenuFromKeyboard(e);
				}}
				{...swipeHandlers}
				onClick={() => {
					if (selecting) toggleSelect(channel.id, msg.id);
				}}
				className={`group flex -mx-4 px-4 overflow-x-clip transition-colors relative select-none outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/60 ${
					// In selection mode the spacing between rows becomes padding, so neighbouring selected rows (grouped
					// ones included) paint one continuous band instead of striped boxes with margin gaps. The totals match
					// the normal margins, so entering the mode does not move anything. The pointer cursor and no text
					// selection apply to the whole row, text included (the global .cursor-pointer rule covers children).
					selecting
						? `cursor-pointer [&_*]:!select-none ${bubble ? `pb-[3px] ${grouped ? 'pt-[3px]' : 'pt-[7px]'}` : `pb-1 ${grouped ? 'pt-0.5' : isMobile ? 'pt-2.5' : 'pt-[18px]'}`}`
						: `cursor-default ${bubble ? 'py-[3px]' : 'mb-0.5 py-0.5'} ${!grouped ? (bubble ? 'mt-1' : isMobile ? 'mt-2' : 'mt-4') : ''}`
				} ${
					selected
						? 'bg-selected border-s-2 border-transparent'
						: isMentioned && !bubble
						? 'bg-mention border-s-2 border-mention-border hover:opacity-90'
						: 'hover:bg-hover-chat border-s-2 border-transparent'
				}`}
				style={{ touchAction: 'pan-y' }}
			>
				<SwipeIndicator ref={swipeStripRef} />

				{selecting && (
					<span
						aria-hidden="true"
						className={`relative z-10 me-3 mt-1 flex h-5 w-5 shrink-0 items-center justify-center rounded-full border ${
							selected ? 'border-primary bg-primary text-primary-foreground' : 'border-muted-foreground/60'
						}`}
					>
						{selected && <IconCheck size={12} />}
					</span>
				)}
				<div
					ref={swipeBodyRef}
					className={`flex flex-1 min-w-0 relative z-10 ${bubble ? `items-end gap-2 ${isOwn ? 'justify-end' : 'justify-start'}` : ''}`}
					data-swiping="false"
				>
					{/* The one hover affordance: a quiet "more" button that opens the same menu as a right-click. */}
					{canAct && !isMobile && (
						<button
							type="button"
							data-no-swipe
							aria-haspopup="menu"
							aria-label={t('chat.menu.more')}
							title={t('chat.menu.more')}
							onClick={(e) => {
								e.stopPropagation();
								const r = e.currentTarget.getBoundingClientRect();
								e.currentTarget.dispatchEvent(
									new MouseEvent('contextmenu', { bubbles: true, cancelable: true, button: 2, clientX: r.left, clientY: r.bottom + 4 }),
								);
							}}
							className="absolute end-1 -top-2.5 z-20 flex h-6 w-6 items-center justify-center rounded-full border border-border/60 bg-background/90 text-muted-foreground opacity-0 shadow-sm outline-none transition-opacity hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring group-hover:opacity-100"
						>
							<IconMore size={14} aria-hidden />
						</button>
					)}

				<ConfirmModal
					isOpen={showDeleteConfirm}
					onClose={() => setShowDeleteConfirm(false)}
					onConfirm={handleDelete}
					title={t('chat.action_delete')}
					message={t('chat.delete_confirm')}
					confirmText={t('chat.selection.delete')}
					variant="danger"
				/>

					{bubble ? (
						<>
							{/* Others sit on the leading side; in groups the avatar stands beside the last bubble of a block. */}
							{!isOwn && !isDM && (
								<div className={`flex shrink-0 self-end ${isMobile ? 'w-8' : 'w-10'}`}>
									{last && (
										<button type="button" onClick={openSender} aria-label={senderName} className="cursor-pointer rounded-full">
											<Avatar userId={msg.sender_id} avatarId={channel.member_avatars?.[msg.sender_id]} size={isMobile ? 32 : 40} />
										</button>
									)}
								</div>
							)}
							<div className={`flex min-w-0 flex-col ${isOwn ? 'items-end' : 'items-start'} ${isMobile ? 'max-w-[85%]' : 'max-w-[68%]'}`}>
								<BubbleContext.Provider value={bubbleCtx}>
<div className="relative isolate min-w-0 max-w-full">
<div
	data-bubble={isOwn ? 'own' : 'incoming'}
	data-bare={bareBubble ? '' : undefined}
	className={`relative min-w-0 max-w-full ${
		bareBubble
			? 'overflow-visible'
			: `overflow-hidden shadow-bubble ${bubbleCorners(isOwn, grouped, last && claim !== 'bleed')} ${claim === 'bleed' ? '' : 'px-3.5 py-2.5'} ${isOwn ? 'bg-message-own text-message-own-foreground' : 'bg-message-incoming text-message-incoming-foreground'}`
	} ${claim === 'bleed' ? 'w-[360px]' : ''} ${isMentioned && !isOwn ? 'ring-1 ring-mention-border' : ''}`}
>
											{showName && (
												<div className={`mb-0.5 flex flex-nowrap items-center gap-1.5 ${claim === 'bleed' ? 'px-3.5 pt-2.5' : ''}`}>
													<span
														role="button"
														tabIndex={0}
														onClick={openSender}
														onKeyDown={(e) => e.key === 'Enter' && openSender()}
														className="cursor-pointer truncate text-[13px] font-semibold leading-[18px] text-[hsl(var(--name-h)_58%_33%)] hover:underline dark:text-[hsl(var(--name-h)_70%_74%)]"
														style={{ ['--name-h' as string]: senderHue(msg.sender_id) }}
													>
														{senderName}
													</span>
													{channel.member_bots?.[msg.sender_id] && <BotBadge parent={channel.member_bot_parents?.[msg.sender_id]} onParentClick={openParent} onClick={openSender} verified={channel.member_verified?.[msg.sender_id]} className="self-center" />}
													{channel.member_remote?.[msg.sender_id] && (
														<RemoteBadge domain={channel.member_domains?.[msg.sender_id] || channel.federated_domain || ''} className="self-center" />
													)}
												</div>
											)}
											{msg.reply_to_id && (
												<div className={claim === 'bleed' ? 'px-3.5 pb-1 pt-1.5' : ''}>
													<div
														className={`mb-1 flex min-w-0 select-none flex-col rounded-e-md border-s-[3px] bg-[color-mix(in_srgb,currentColor_8%,transparent)] px-2 py-0.5 text-[13px] leading-[18px] ${isOwn ? 'border-current' : 'border-link'}`}
													>
														<span
															{...(openReplyTarget ? { role: 'button', tabIndex: 0, onClick: openReplyTarget, onKeyDown: (e: ReactKeyboardEvent) => e.key === 'Enter' && openReplyTarget() } : {})}
															className={`truncate font-semibold ${isOwn ? '' : 'text-link'} ${openReplyTarget ? 'cursor-pointer hover:underline' : ''}`}
														>
															{replyName}
														</span>
														<span dir={textDirection(replyTarget?.type === 'text' ? replyTarget.text : undefined)} className="align-ui-start truncate opacity-80">
															{replySnippet}
														</span>
													</div>
												</div>
											)}
											{body}
</div>
{last && !bareBubble && claim !== 'bleed' && <BubbleTail own={isOwn} />}
</div>
								</BubbleContext.Provider>
							</div>
						</>
					) : (
						<>
				<div
					className={`flex shrink-0 ${isMobile ? 'w-[40px]' : 'w-[55px]'} pt-1`}
				>
					{!grouped ? (
						<button type="button" onClick={openSender} aria-label={senderName} className="h-fit cursor-pointer rounded-full">
							<Avatar
								userId={msg.sender_id}
								avatarId={channel.member_avatars?.[msg.sender_id]}
								size={isMobile ? 32 : 40}
							/>
						</button>
					) : (
						<div
							className={`w-full text-center text-transparent group-hover:text-muted-foreground select-none shrink-0 ${isMobile ? 'text-[9px] whitespace-nowrap' : 'pt-1 text-[10px]'}`}
						>
							<bdi dir="ltr">{formatTime(msg.sent_at)}</bdi>
						</div>
					)}
				</div>
				<div
					className={`flex flex-col min-w-0 flex-1 relative ${isMobile ? 'gap-0.5' : ''}`}
				>
					{msg.reply_to_id && (
						<div className="flex items-center gap-1 mb-1 h-5 select-none relative group/reply-target">
							<IconCornerUpLeft
								size={14}
								className={`text-muted-foreground/40 shrink-0 ${isMobile ? 'ms-[-13px]' : 'ms-[-17px]'}`}
							/>

							<div className="flex items-center gap-1.5 min-w-0 opacity-70 hover:opacity-100 transition-opacity">
								<Avatar
									userId={replyTarget?.sender_id || ''}
									avatarId={
										replyTarget
											? channel.member_avatars?.[replyTarget.sender_id]
											: undefined
									}
									size={14}
								/>
								<span
									{...(openReplyTarget ? { role: 'button', tabIndex: 0, onClick: openReplyTarget, onKeyDown: (e: ReactKeyboardEvent) => e.key === 'Enter' && openReplyTarget() } : {})}
									className="font-bold text-[13px] text-muted-foreground hover:text-foreground cursor-pointer truncate max-w-[120px]"
								>
									{replyTarget
										? channel.member_names?.[replyTarget.sender_id] ||
											replyTarget.sender_id
										: t('chat.unknown_user')}
								</span>
								<span dir={textDirection(replyTarget?.type === 'text' ? replyTarget.text : undefined)} className="text-[13px] truncate text-muted-foreground/80 hover:text-foreground cursor-pointer italic max-w-[60%]">
									{replyTarget
										? replyTarget.type === 'text'
											? <EmojiText text={stripMarkdown(replyTarget.text ?? '')} em={1.25} />
											: `[${replyTarget.type}]`
										: t('chat.reply_missing')}
								</span>
							</div>
						</div>
					)}
					{!grouped && (
						<div
							className={`flex gap-2 flex-nowrap ${isMobile ? 'items-center mb-1' : 'items-baseline mb-0.5'}`}
						>
							<span
								role="button"
								tabIndex={0}
								onClick={openSender}
								onKeyDown={(e) => e.key === 'Enter' && openSender()}
								className={`font-semibold text-foreground tracking-wide hover:underline cursor-pointer truncate ${isMobile ? 'text-sm font-medium' : 'text-[15px]'}`}
							>
								{channel.member_names?.[msg.sender_id] || msg.sender_id}
							</span>
							{channel.member_bots?.[msg.sender_id] && <BotBadge parent={channel.member_bot_parents?.[msg.sender_id]} onParentClick={openParent} onClick={openSender} verified={channel.member_verified?.[msg.sender_id]} className="self-center" />}
							{channel.member_remote?.[msg.sender_id] && (
								<RemoteBadge
									domain={channel.member_domains?.[msg.sender_id] || channel.federated_domain || ''}
									className="self-center"
								/>
							)}
							<span
								className={`text-muted-foreground shrink-0 ${isMobile ? 'text-[9px] whitespace-nowrap' : 'text-xs'}`}
							>
								<bdi dir="ltr">{formatTime(msg.sent_at)}</bdi>
							</span>
						</div>
					)}
						{body}
				</div>

						</>
					)}
				</div>
			{picker && (
				<ReactionMorePicker
					point={picker}
					onPick={(emoji) => {
						setPicker(null);
						react(emoji);
					}}
					onClose={() => setPicker(null)}
				/>
			)}
			{showReport && <ReportDialog target={{ kind: 'message', channel, message: msg, messages: getReportContext?.() ?? [msg] }} onOpenChange={setShowReport} />}
			{profile.target && (
				<UserProfileModal
					userId={profile.target.userId}
					notFound={profile.target.notFound}
					channelId={channel.id}
					open
					onOpenChange={(open) => !open && profile.close()}
				/>
			)}
		</div>
		</MessageContextMenu>
	);
});

MessageItem.displayName = 'MessageItem';

