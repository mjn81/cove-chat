import { memo } from 'react';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { useTranslation } from 'react-i18next';
import {
	Archive,
	ArchiveRestore,
	ArrowDown,
	ArrowUp,
	Bell,
	BellOff,
	MessageSquare,
	Pin,
	PinOff,
	Trash2,
	User,
	Volume2,
} from 'lucide-react';

import { Avatar, ChannelInitialsAvatar, SavedAvatar } from '@/components/Avatar';
import { isSavedChannel } from '@/utils/channel';
import {
	ContextMenu,
	ContextMenuContent,
	ContextMenuItem,
	ContextMenuSeparator,
	ContextMenuSub,
	ContextMenuSubContent,
	ContextMenuSubTrigger,
	ContextMenuTrigger,
} from '@/components/ui/context-menu';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { StatusDot } from '@/domains/users/components/status-dot';
import { RemoteBadge } from '@/domains/federation/components/remote-badge';
import { normalizeStatus } from '@/domains/users/utils/status';
import { getFileUrl } from '@/api/client';
import { useVoiceStore } from '@/store/voiceStore';
import { useTypingStore } from '@/store/typingStore';
import { activeTypers } from '@/lib/typing';
import { getChannelDisplayName } from '@/store/store';
import { cn } from '@/lib/utils';
import { useChatPrefsActions } from '../hooks/use-chat-prefs-actions';
import { useComposerDrafts } from '@/domains/messages/store/composer-drafts.store';
import { rowDraftPreview } from '@/domains/drafts/utils/drafts';
import { isMuted, MUTE_DURATIONS } from '../utils/chat-prefs';
import type { AuthUser, Channel } from '@/types/api';

interface ChannelRowProps {
	ch: Channel;
	isGroup: boolean;
	user: AuthUser | null;
	isActive: boolean;
	isBlocked?: boolean;
	/** Icon-only rail mode: avatar with tooltip instead of text. */
	isCollapsed?: boolean;
	onSelect: (ch: Channel) => void;
	onDeleteDM: (ch: Channel) => void;
	onViewProfile: (userId: string) => void;
	/** A pinned chat can move one step up / down among the pinned ones. */
	canMoveUp?: boolean;
	canMoveDown?: boolean;
}

interface RowBadgesProps {
	hasVoice: boolean;
	isCollapsed?: boolean;
	unreadCount: number;
	mentioned?: boolean;
	muted?: boolean;
}

/** Voice-active and (collapsed-only) unread badges pinned to an avatar corner. */
const RowBadges = ({ hasVoice, isCollapsed, unreadCount, muted, mentioned }: RowBadgesProps) => (
	<>
		{hasVoice && (
			<div
				className={cn(
					'absolute -top-1 z-10 rounded-full border-2 border-secondary bg-success p-1 text-success-foreground shadow-md animate-in zoom-in duration-200',
					isCollapsed ? '-start-1' : '-end-1',
				)}
			>
				<Volume2 size={10} fill="currentColor" className="animate-pulse" />
			</div>
		)}
		{isCollapsed && (unreadCount > 0 || mentioned) && (
			<div
				className={cn(
					'absolute -top-1 -end-1 z-10 flex h-[16px] min-w-[16px] items-center justify-center rounded-full border-2 border-secondary px-1 text-[10px] font-bold leading-none tabular-nums shadow-sm',
					muted && !mentioned ? 'bg-muted-foreground text-background' : 'bg-primary text-primary-foreground',
				)}
			>
				{mentioned ? '@' : unreadCount > 9 ? '9+' : unreadCount}
			</div>
		)}
	</>
);

/**
 * One conversation in the sidebar list: avatar (with presence for DMs),
 * name, preview/voice subtitle, unread badge and a context menu.
 */
export const ChannelRow = memo(
	({
		ch,
		isGroup,
		user,
		isActive,
		isBlocked,
		isCollapsed,
		onSelect,
		onDeleteDM,
		onViewProfile,
		canMoveUp,
		canMoveDown,
	}: ChannelRowProps) => {
		const { t } = useTranslation();
		const prefs = useChatPrefsActions();
		const muted = isMuted(ch);
		const saved = isSavedChannel(ch);
		// Radix menus default to left-to-right; follow the page so icons, text and submenus flip with Arabic (Farsi stays left-to-right by design).
		const menuDir = document.documentElement.dir === 'rtl' ? 'rtl' : 'ltr';
		const display = getChannelDisplayName(ch, user?.id ?? '');
		const voiceCount = useVoiceStore((state) => state.participants[ch.id]?.length ?? 0);
		const hasVoice = voiceCount > 0;
		const otherMemberId = ch.members.find((m) => m !== user?.id) || ch.id;
		const otherStatus = ch.member_statuses?.[otherMemberId];
		const unreadCount = !isActive ? (ch.unread_count ?? 0) : 0;
		// The "@" badge shows even in a muted chat: a mention of you is worth seeing.
		const mentionCount = !isActive ? (ch.unread_mentions ?? 0) : 0;

		const someoneTyping = useTypingStore((s) => activeTypers(s.typing, ch.id, Date.now(), user?.id).length > 0);

		// A chat with an unsent draft shows it ("Draft: ...") in place of its last message, as long as it is not the open one.
		const draftText = useComposerDrafts((s) => s.drafts[ch.id]?.text);
		const draft = rowDraftPreview(draftText, { isActive, hasVoice, someoneTyping });

		const subtitle = hasVoice
			? t('sidebar.in_voice_call', { count: voiceCount })
			: (someoneTyping ? t('typing.preview') : '') ||
				ch.last_message_preview ||
				(saved
					? t('savedMessages.emptyTitle')
					: isGroup
					? ch.description || t('sidebar.members_count', { count: ch.members?.length ?? 0 })
					: t(`status.${normalizeStatus(otherStatus)}`));

		const avatarNode = (
			<div className="pointer-events-none relative shrink-0">
				{saved ? (
					<SavedAvatar size={40} />
				) : isGroup ? (
					ch.avatar_id ? (
						<div className="h-10 w-10 shrink-0 overflow-hidden rounded-full border border-border/40 bg-secondary">
							<img
								src={getFileUrl(ch.avatar_id)}
								alt={ch.name}
								className="h-full w-full object-cover"
								draggable={false}
							/>
						</div>
					) : (
						<ChannelInitialsAvatar id={ch.id} name={ch.name} size={40} />
					)
				) : (
					<>
						<Avatar
							userId={otherMemberId}
							avatarId={ch.member_avatars?.[otherMemberId]}
							size={40}
						/>
						<StatusDot
							status={otherStatus}
							className="absolute -bottom-0.5 -end-0.5 z-10 border-2 border-secondary"
						/>
					</>
				)}
				<RowBadges hasVoice={hasVoice} isCollapsed={isCollapsed} unreadCount={unreadCount} muted={muted} mentioned={mentionCount > 0} />
			</div>
		);

		const rowClassName = cn(
			'flex w-full cursor-pointer select-none items-center rounded-md transition-colors duration-150',
			isCollapsed ? 'justify-center p-1.5' : 'gap-3 px-2 py-2',
			isActive
				? 'bg-accent text-foreground'
				: isBlocked
					? 'text-muted-foreground/60 opacity-60 hover:bg-accent/40 hover:text-foreground'
					: 'text-muted-foreground hover:bg-accent/50 hover:text-foreground',
		);

		const row = isCollapsed ? (
			<TooltipProvider delayDuration={0}>
				<Tooltip>
					<TooltipTrigger asChild>
						<div onClick={() => onSelect(ch)} className={rowClassName}>
							{avatarNode}
						</div>
					</TooltipTrigger>
					<TooltipContent side="right" className="flex items-center gap-1.5 font-bold">
						<span><EmojiText text={display} em={1.25} /></span>
						{unreadCount > 0 && (
							<span
								className={cn(
									'rounded-full px-1.5 py-0.5 text-[10px] font-bold tabular-nums',
									muted ? 'bg-muted-foreground text-background' : 'bg-primary text-primary-foreground',
								)}
							>
								{unreadCount}
							</span>
						)}
					</TooltipContent>
				</Tooltip>
			</TooltipProvider>
		) : (
			<div onClick={() => onSelect(ch)} className={rowClassName}>
				{avatarNode}
				<div className="pointer-events-none flex min-w-0 flex-1 select-none flex-col justify-center">
					<div className="flex items-center gap-2">
						<span className="truncate text-[14px] font-medium leading-tight"><EmojiText text={display} em={1.25} /></span>
						{muted && (
							<BellOff
								className="h-3 w-3 shrink-0 text-muted-foreground/70"
								aria-label={t('sidebar.muted')}
							/>
						)}
						{ch.federated_domain && <RemoteBadge domain={ch.federated_domain} />}
						{isBlocked && (
							<span className="shrink-0 rounded bg-destructive/10 px-1 text-[10px] font-semibold text-destructive">
								{t('sidebar.blocked')}
							</span>
						)}
					</div>
					<span
						// Message text follows its own script: an English preview in an RTL UI would otherwise
						// push its punctuation and ellipsis to the wrong end. A draft keeps the UI's direction for its
						// prefix and isolates the typed text (bdi) instead.
						dir={draft ? undefined : 'auto'}
						className={cn(
							'mt-0.5 truncate text-[11px] leading-tight',
							hasVoice ? 'font-medium text-success' : 'text-muted-foreground/80',
						)}
					>
						{/* Previews are plain text; emoji go through the same renderer as chat messages so they never show as boxes. */}
						{draft ? (
							<>
								<span className="font-medium text-draft">{t('drafts.prefix')}</span>{' '}
								<bdi data-testid="row-draft">
									<EmojiText text={draft} em={1.25} />
								</bdi>
							</>
						) : (
							<EmojiText text={subtitle} em={1.25} />
						)}
					</span>
				</div>

				{ch.pinned && unreadCount === 0 && (
					<Pin className="pointer-events-none h-3.5 w-3.5 shrink-0 text-muted-foreground/70" aria-label={t('sidebar.pinned')} />
				)}
				{mentionCount > 0 && (
					<div
						title={t('sidebar.unread_mentions', { count: mentionCount })}
						aria-label={t('sidebar.unread_mentions', { count: mentionCount })}
						className="pointer-events-none flex h-[19px] min-w-[19px] shrink-0 select-none items-center justify-center rounded-full bg-primary px-1 text-[11.5px] font-bold leading-none text-primary-foreground shadow-sm"
					>
						@
					</div>
				)}
				{unreadCount > 0 && (
					<div
						className={cn(
							'pointer-events-none flex h-[19px] min-w-[19px] shrink-0 select-none items-center justify-center rounded-[5px] px-1 text-[11.5px] font-bold leading-none tabular-nums shadow-sm',
							muted ? 'bg-muted-foreground text-background' : 'bg-primary text-primary-foreground',
						)}
					>
						<span className="flex -translate-y-[0.5px] items-center justify-center leading-none">
							{unreadCount}
						</span>
					</div>
				)}
			</div>
		);

		return (
			<ContextMenu dir={menuDir}>
				<ContextMenuTrigger asChild>{row}</ContextMenuTrigger>
				<ContextMenuContent className="w-48 border-border bg-popover text-foreground">
					<ContextMenuItem onClick={() => onSelect(ch)} className="cursor-pointer gap-2">
						<MessageSquare className="h-4 w-4" />
						<span>{isGroup ? t('sidebar.open_channel') : t('sidebar.open_chat')}</span>
					</ContextMenuItem>
					<ContextMenuSeparator className="bg-border" />
					{!ch.archived && (
						<ContextMenuItem
							onClick={() => void prefs.pin(ch.id, !ch.pinned)}
							className="cursor-pointer gap-2"
						>
							{ch.pinned ? <PinOff className="h-4 w-4" /> : <Pin className="h-4 w-4" />}
							<span>{ch.pinned ? t('sidebar.unpin') : t('sidebar.pin')}</span>
						</ContextMenuItem>
					)}
					{ch.pinned && canMoveUp && (
						<ContextMenuItem onClick={() => void prefs.move(ch.id, -1)} className="cursor-pointer gap-2">
							<ArrowUp className="h-4 w-4" />
							<span>{t('sidebar.move_up')}</span>
						</ContextMenuItem>
					)}
					{ch.pinned && canMoveDown && (
						<ContextMenuItem onClick={() => void prefs.move(ch.id, 1)} className="cursor-pointer gap-2">
							<ArrowDown className="h-4 w-4" />
							<span>{t('sidebar.move_down')}</span>
						</ContextMenuItem>
					)}
					{muted ? (
						<ContextMenuItem onClick={() => void prefs.mute(ch.id, null)} className="cursor-pointer gap-2">
							<Bell className="h-4 w-4" />
							<span>{t('sidebar.unmute')}</span>
						</ContextMenuItem>
					) : (
						<ContextMenuSub>
							<ContextMenuSubTrigger className="cursor-pointer gap-2">
								<BellOff className="h-4 w-4" />
								<span>{t('sidebar.mute')}</span>
							</ContextMenuSubTrigger>
							<ContextMenuSubContent className="border-border bg-popover text-foreground">
								{MUTE_DURATIONS.map((d) => (
									<ContextMenuItem
										key={d}
										onClick={() => void prefs.mute(ch.id, d)}
										className="cursor-pointer"
									>
										{t(`sidebar.mute_for.${d}`)}
									</ContextMenuItem>
								))}
							</ContextMenuSubContent>
						</ContextMenuSub>
					)}
					<ContextMenuItem
						onClick={() => void prefs.archive(ch.id, !ch.archived)}
						className="cursor-pointer gap-2"
					>
						{ch.archived ? <ArchiveRestore className="h-4 w-4" /> : <Archive className="h-4 w-4" />}
						<span>{ch.archived ? t('sidebar.unarchive') : t('sidebar.archive')}</span>
					</ContextMenuItem>
					{!isGroup && (
						<>
							<ContextMenuSeparator className="bg-border" />
							<ContextMenuItem
								onClick={() => onViewProfile(otherMemberId)}
								className="cursor-pointer gap-2"
							>
								<User className="h-4 w-4" />
								<span>{t('sidebar.view_profile')}</span>
							</ContextMenuItem>
							<ContextMenuSeparator className="bg-border" />
							<ContextMenuItem
								onClick={() => onDeleteDM(ch)}
								className="cursor-pointer gap-2 text-destructive focus:bg-destructive/10 focus:text-destructive"
							>
								<Trash2 className="h-4 w-4" />
								<span>{t('sidebar.delete_chat')}</span>
							</ContextMenuItem>
						</>
					)}
				</ContextMenuContent>
			</ContextMenu>
		);
	},
);

ChannelRow.displayName = 'ChannelRow';
