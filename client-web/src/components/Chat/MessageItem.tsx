import { useState, useRef, useMemo, memo, useEffect, useCallback, type Key } from 'react';

import { useAuthStore } from '@/store/store';
import { Avatar } from '../Avatar';
import { type Message, type Channel } from '@/types/api';
import { FileBubble } from './FileBubble';
import { VideoMessageBubble } from './VideoMessageBubble';
import { usePinActions, useIsPinned } from '@/domains/pins/hooks/use-pins';
import { Flag, Pin, PinOff, Reply, Pencil, Trash2, Bookmark, CornerUpLeft, CornerUpRight, Loader2, AlertCircle, Check, CheckCircle2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { wsEditMessage, wsDeleteMessage, wsSetReaction } from '@/ws';
import { toast } from 'sonner';
import { ReactionPicker } from '@/domains/reactions/components/reaction-picker';
import { ReactionChips } from '@/domains/reactions/components/reaction-chips';
import { reactionBlock, reactionErrorKey, reactionToggle } from '@/domains/reactions/utils/reactions';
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
import { useLongPress } from '@/hooks/use-long-press';
import { UserProfileModal } from '../UserProfileModal';
import { ReportDialog } from '@/domains/reports/components/report-dialog';
import { canReportMessage } from '@/domains/reports/utils/reports';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { BigEmoji } from '@/domains/emoji/components/big-emoji';
import { StickerMessage } from '@/domains/stickers/components/sticker-message';
import { PollMessage } from '@/domains/polls/components/poll-message';
import { PackShareCard } from '@/domains/stickers/components/pack-share-card';
import { BotBadge } from '@/domains/bots/components/bot-badge';
import { DeliveryStatus } from '@/domains/federation/components/delivery-status';
import { SeenSummary, SeenTicks } from '@/domains/messages/components/seen-status';
import type { SeenInfo } from '@/domains/messages/utils/seen';
import { RemoteBadge } from '@/domains/federation/components/remote-badge';
import { otherServers } from '@/domains/federation/utils/federation';
import { BotMessage } from '@/domains/bots/components/bot-message';
import { parsePackShare } from '@/domains/stickers/utils/pack-share';
import { useEmojiMessageClass } from '@/domains/emoji/hooks/use-emoji-message-class';
import { useSaveMessage } from '@/domains/messages/hooks/use-save-message';
import { isSavedChannel } from '@/utils/channel';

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
		const [showMobileMenu, setShowMobileMenu] = useState(false);
		const [showReport, setShowReport] = useState(false);
		// The reaction popover is portalled out of the toolbar, so the toolbar must stay up while it is open.
		const [pickerOpen, setPickerOpen] = useState(false);
		const [dragX, setDragX] = useState(0);
		const isOwn = user?.id === msg.sender_id;
		const packShareId = msg.type === 'text' ? parsePackShare(msg.text) : null;
		const emojiClass = useEmojiMessageClass(msg.type === 'text' ? msg.text : undefined);

		const isMobile = useMediaQuery('(max-width: 768px)');
		const dragStartX = useRef<number | null>(null);
		const isDragging = useRef(false);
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

		const handleDragStart = (x: number) => {
			dragStartX.current = x;
			isDragging.current = true;
		};

		const handleDragMove = (x: number) => {
			if (dragStartX.current === null) return;
			const delta = x - dragStartX.current;
			// Allow dragging both ways (negative for reply, positive for forward)
			const clamped = Math.max(delta, -120);
			// For now, resistance for positive delta to show it's possible but fix the scrollbar
			setDragX(Math.min(clamped, 120));
		};

		const handleDragEnd = () => {
			if (dragX < -80) {
				onReply?.(msg);
			} else if (dragX > 80) {
				onForward?.(msg);
			}
			setDragX(0);
			dragStartX.current = null;
			isDragging.current = false;
		};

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
		const [profileUserId, setProfileUserId] = useState<string | null>(null);

		useEffect(() => {
			if (!copied) return;
			const id = setTimeout(() => setCopied(false), 1400);
			return () => clearTimeout(id);
		}, [copied]);

		/** Long-press copies the pressed link (without its mailto: prefix) or, anywhere else, the whole message. */
		const copyPressed = useCallback(
			async (target: EventTarget | null) => {
				const link = (target as Element | null)?.closest?.('a[href]');
				const value = link ? (link.getAttribute('href') ?? '').replace(/^mailto:/, '') : msg.text;
				if (!value) return;
				try {
					await navigator.clipboard.writeText(value);
					setCopied(true);
				} catch {
					// Clipboard can be unavailable (insecure context / denied permission); nothing useful to show.
				}
			},
			[msg.text],
		);
		const longPress = useLongPress(copyPressed);

		/** Resolves a typed @username to a channel member id (names are unique, compared case-insensitively). */
		const memberIdForMention = (username: string) =>
			Object.entries(channel.member_names ?? {}).find(([, name]) => name.toLowerCase() === username.toLowerCase())?.[0] ?? null;

		/** Mentions open the member's profile; everything else (links, code, emphasis) comes from the Markdown renderer. */
		const renderMention = (value: string, key: Key) => {
			const word = value.substring(1).toLowerCase();
			const isMe =
				user?.username === value.substring(1) ||
				(word === 'everyone' && !!msg.mention_everyone) ||
				(word === 'here' && !!msg.mention_here);
			const open = () => {
				const id = memberIdForMention(value.substring(1));
				if (id) setProfileUserId(id);
			};
			return (
				<span
					key={key}
					role="button"
					tabIndex={0}
					onClick={open}
					onKeyDown={(e) => {
						if (e.key === 'Enter') open();
					}}
					className={`rounded-[3px] px-[2px] font-medium transition-colors cursor-pointer ${
						isMe
							? 'bg-primary/20 text-primary hover:bg-primary hover:text-primary-foreground'
							: 'text-primary hover:underline'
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
						<CornerUpRight size={12} className="shrink-0" aria-hidden />
						<bdi className="min-w-0 truncate">{m[1]}</bdi>
					</span>
					{m[2] ? renderText(m[2]) : null}
				</>
			);
		};

		return (
			<div
				onMouseDown={(e) => {
					// Dragging inside message text is a text selection, not a swipe-to-reply gesture.
					if ((e.target as Element).closest?.('[data-selectable]')) return;
					handleDragStart(e.clientX);
				}}
				onMouseMove={(e) => handleDragMove(e.clientX)}
				onMouseUp={handleDragEnd}
				onMouseLeave={handleDragEnd}
				onTouchStart={(e) => handleDragStart(e.touches[0].clientX)}
				onTouchMove={(e) => handleDragMove(e.touches[0].clientX)}
				onTouchEnd={handleDragEnd}
				onClick={() => {
					if (selecting) toggleSelect(channel.id, msg.id);
					else if (isMobile) setShowMobileMenu(!showMobileMenu);
				}}
				className={`group flex mb-0.5 -mx-4 px-4 py-0.5 transition-colors relative select-none cursor-default ${
					!grouped ? (isMobile ? 'mt-2' : 'mt-4') : ''
				} ${
					selected
						? 'bg-primary/10 border-s-2 border-transparent'
						: isMentioned
						? 'bg-mention border-s-2 border-mention-border hover:opacity-90'
						: showMobileMenu && isMobile
							? 'bg-primary/5 border-s-2 border-primary/30'
							: 'hover:bg-accent/30 border-s-2 border-transparent'
				}`}
				style={{ touchAction: 'pan-y' }}
			>
				{/* Dedicated clipping container for swipe indicators */}
				<div className="absolute inset-0 overflow-hidden pointer-events-none z-0">
					{/* Swipe to Reply Indicator (revealed when sliding LEFT) */}
					<div 
						className="absolute end-0 top-0 bottom-0 flex items-center justify-center transition-all"
						style={{ 
							width: '80px',
							opacity: dragX < 0 ? Math.min(Math.abs(dragX) / 60, 1) : 0,
							transform: `translateX(${80 + dragX}px) scale(${dragX < 0 ? Math.min(Math.abs(dragX) / 60, 1.2) : 1})`
						}}
					>
						<div className="bg-primary/10 p-2 rounded-full border border-primary/20">
							<Reply size={20} className="text-primary" />
						</div>
					</div>
	
					{/* Swipe to Forward Indicator (revealed when sliding RIGHT) */}
					<div 
						className="absolute start-0 top-0 bottom-0 flex items-center justify-center transition-all"
						style={{ 
							width: '80px',
							opacity: dragX > 0 ? Math.min(dragX / 60, 1) : 0,
							transform: `translateX(${-80 + dragX}px) scale(${dragX > 0 ? Math.min(dragX / 60, 1.2) : 1})`
						}}
					>
						<div className="bg-primary/10 p-2 rounded-full border border-primary/20">
							<CornerUpLeft size={20} className="text-primary rotate-180" />
						</div>
					</div>
				</div>

				{selecting && (
					<span
						aria-hidden="true"
						className={`relative z-10 me-3 mt-1 flex h-5 w-5 shrink-0 items-center justify-center rounded-full border ${
							selected ? 'border-primary bg-primary text-primary-foreground' : 'border-muted-foreground/60'
						}`}
					>
						{selected && <Check size={12} />}
					</span>
				)}
				<div 
					className={`flex flex-1 min-w-0 transition-transform duration-75 ease-out relative z-10`}
					style={{ transform: `translateX(${dragX}px)` }}
				>
					{/* Action Menu */}
					{!isEditing && !msg.pending && !selecting && (
						<div
							className={`absolute end-4 -top-3 items-center gap-0.5 bg-background border border-border rounded-md shadow-lg overflow-hidden z-20 ${
								(showMobileMenu && isMobile) || pickerOpen
									? 'flex animate-in zoom-in-95 duration-150'
									: 'hidden group-hover:flex'
							}`}
							style={{ transform: `translateX(${-dragX}px)` }} // Counter-translate to keep it visible
						>
						{canReact && (
							<ReactionPicker
								onPick={(emoji) => {
									react(emoji);
									if (isMobile) setShowMobileMenu(false);
								}}
								onOpenChange={setPickerOpen}
							/>
						)}
						<button
							onClick={(e) => {
								e.stopPropagation();
								onReply?.(msg);
								if (isMobile) setShowMobileMenu(false);
							}}
							className="p-1.5 hover:bg-accent text-muted-foreground hover:text-foreground transition-colors border-s border-border"
							title={t('chat.action_reply')}
						>
							<Reply size={14} />
						</button>
						<button
							onClick={(e) => {
								e.stopPropagation();
								toggleSelect(channel.id, msg.id);
								if (isMobile) setShowMobileMenu(false);
							}}
							className="p-1.5 hover:bg-accent text-muted-foreground hover:text-foreground transition-colors border-s border-border"
							title={t('chat.action_select')}
						>
							<CheckCircle2 size={14} />
						</button>
						{canSave(msg) && (
							<button
								onClick={(e) => {
									e.stopPropagation();
									void save(msg);
									if (isMobile) setShowMobileMenu(false);
								}}
								className="p-1.5 hover:bg-accent text-muted-foreground hover:text-foreground transition-colors border-s border-border"
								title={t('savedMessages.save')}
							>
								<Bookmark size={14} />
							</button>
						)}
						{pinAllowed && (
							<button
								onClick={(e) => {
									e.stopPropagation();
									void setPin(msg.id, !isPinned);
									if (isMobile) setShowMobileMenu(false);
								}}
								className="p-1.5 hover:bg-accent text-muted-foreground hover:text-foreground transition-colors border-s border-border"
								title={isPinned ? t('chat.pins.unpin') : t('chat.pins.pin')}
								aria-label={isPinned ? t('chat.pins.unpin') : t('chat.pins.pin')}
							>
								{isPinned ? <PinOff size={14} /> : <Pin size={14} />}
							</button>
						)}
						{canReportMessage(msg, user?.id, channel) && (
							<button
								onClick={(e) => {
									e.stopPropagation();
									setShowReport(true);
									if (isMobile) setShowMobileMenu(false);
								}}
								className="p-1.5 hover:bg-destructive/10 text-muted-foreground hover:text-destructive transition-colors border-s border-border"
								title={t('reports.report')}
								aria-label={t('reports.report')}
								data-testid="report-message"
							>
								<Flag size={14} />
							</button>
						)}
						{isOwn && msg.type === 'text' && (
							<button
								onClick={(e) => {
									e.stopPropagation();
									setEditValue(msg.text || '');
									setIsEditing(true);
									if (isMobile) setShowMobileMenu(false);
								}}
								className="p-1.5 hover:bg-accent text-muted-foreground hover:text-foreground transition-colors border-s border-border"
								title={t('chat.action_edit')}
							>
								<Pencil size={14} />
							</button>
						)}
						{isOwn && (
							<button
								onClick={(e) => {
									e.stopPropagation();
									setShowDeleteConfirm(true);
									if (isMobile) setShowMobileMenu(false);
								}}
								className="p-1.5 hover:bg-destructive/10 text-muted-foreground hover:text-destructive transition-colors border-s border-border"
								title={t('chat.action_delete')}
							>
								<Trash2 size={14} />
							</button>
						)}
					</div>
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

				<div
					className={`flex shrink-0 ${isMobile ? 'w-[40px]' : 'w-[55px]'} pt-1`}
				>
					{!grouped ? (
						<Avatar
							userId={msg.sender_id}
							avatarId={channel.member_avatars?.[msg.sender_id]}
							size={isMobile ? 32 : 40}
						/>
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
							<CornerUpLeft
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
								<span className="font-bold text-[13px] text-muted-foreground hover:text-foreground cursor-pointer truncate max-w-[120px]">
									{replyTarget
										? channel.member_names?.[replyTarget.sender_id] ||
											replyTarget.sender_id
										: t('chat.unknown_user')}
								</span>
								<span className="text-[13px] truncate text-muted-foreground/80 hover:text-foreground cursor-pointer italic max-w-[60%]">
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
								className={`font-semibold text-foreground tracking-wide hover:underline cursor-pointer truncate ${isMobile ? 'text-sm font-medium' : 'text-[15px]'}`}
							>
								{channel.member_names?.[msg.sender_id] || msg.sender_id}
							</span>
							{channel.member_bots?.[msg.sender_id] && <BotBadge className="self-center" />}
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
												className="text-primary hover:underline cursor-pointer"
												onClick={cancelEditing}
											>
												{t('chat.edit_cancel')}
											</span>
										</span>
										<span className="text-muted-foreground">•</span>
										<span className="text-muted-foreground">
											{t('chat.edit_enter')}{' '}
											<span
												className="text-primary hover:underline cursor-pointer"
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
								<div className={msg.pending ? 'opacity-60' : ''} {...longPress}>
									<BigEmoji text={msg.text} classification={emojiClass} />
								</div>
							) : (
								<div
									className={`relative text-[15px] text-foreground/90 leading-[22px] whitespace-pre-wrap break-words flex-1 min-w-0 rounded-sm ${isMobile ? '' : 'select-text cursor-text'} ${msg.pending ? 'opacity-60' : ''} ${copied ? 'animate-copy-flash' : ''}`}
									dir="auto"
									data-selectable={isMobile ? undefined : ''}
									{...longPress}
								>
									{copied && (
										<span
											role="status"
											className="animate-copy-pop pointer-events-none absolute -top-7 start-0 z-30 flex items-center gap-1 rounded-md border border-border bg-popover px-2 py-1 text-xs font-medium text-foreground"
										>
											<Check size={12} className="text-success" />
											{t('chat.copied')}
										</span>
									)}
									{msg.text ? renderBody(msg.text) : t('chat.encrypted_placeholder')}
									{msg.edited_at && (
										<span className="text-[10px] text-muted-foreground ms-1 inline-block select-none">
											{t('chat.edited')}
										</span>
									)}
									{/* The delivery tick sits at the end of the last text line, WhatsApp-style, instead of on its own row below. */}
									{isOwn && otherServers(channel).length > 0 && !msg.pending && (
										<DeliveryStatus msg={msg} domain={otherServers(channel).join(', ')} />
									)}
									{isOwn && seen && !msg.pending && <SeenTicks info={seen} nameOf={seenName} />}
								</div>
							)}
							{msg.type === 'text' && msg.preview && !isEditing && (
								<LinkPreviewCard channelId={channel.id} blob={msg.preview} text={msg.text} />
							)}
							{msg.type === 'text' && !msg.preview && !isEditing && !msg.pending && msg.text && (
								<FetchedLinkPreviewCard text={msg.text} />
							)}
							{msg.pending === 'sending' && (
								<div className="flex items-center gap-1 text-[10px] text-muted-foreground mt-0.5">
									<Loader2 size={10} className="animate-spin" />
									<span>{t('chat.sending')}</span>
								</div>
							)}
							{msg.pending === 'failed' && (
								<div className="flex items-center gap-1.5 text-[10px] text-destructive mt-0.5">
									<AlertCircle size={10} />
									<span>{t('chat.send_failed')}</span>
									<button
										type="button"
										onClick={() => (msg as any)._retry?.()}
										className="underline hover:no-underline font-semibold"
									>
										{t('chat.retry')}
									</button>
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
							<ReactionChips reactions={msg.reactions} names={channel.member_names} onToggle={react} />
						)}
						{/* Text messages carry the tick inline (above); the block form is for bubbles without a text flow. */}
					{isOwn && otherServers(channel).length > 0 && !msg.pending && msg.type !== 'text' && (
						<DeliveryStatus msg={msg} domain={otherServers(channel).join(', ')} inline={false} />
					)}
					{isOwn && seen && !msg.pending && msg.type !== 'text' && <SeenTicks info={seen} nameOf={seenName} inline={false} />}
					{isOwn && seen?.summary && !msg.pending && <SeenSummary info={seen} nameOf={seenName} />}
				</div>
			</div>
			{showReport && <ReportDialog target={{ kind: 'message', channel, message: msg, messages: getReportContext?.() ?? [msg] }} onOpenChange={setShowReport} />}
			{profileUserId && (
				<UserProfileModal
					userId={profileUserId}
					channelId={channel.id}
					open
					onOpenChange={(open) => !open && setProfileUserId(null)}
				/>
			)}
		</div>
	);
});

MessageItem.displayName = 'MessageItem';

