import React, { useEffect, useState } from 'react';
import { useOpenDirectMessage } from '@/domains/channels/hooks/use-open-direct-message';
import { getRelationState } from '@/domains/relationships/utils/relation-state';
import { statusDotClass } from '@/domains/users/utils/status';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconButton, GroupedSection, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@cove-suite/ui';
import { ModalShell } from '@/components/modal-shell';
import { cn } from '@/lib/utils';
import { logger } from '@/utils/logger';
import { useAuthStore } from '@/store/store';
import { apiGetUser, getFileUrl } from '@/api/client';
import { Avatar as MinidenticonAvatar } from '@/components/Avatar';
import { SYSTEM_AVATAR_ID } from '@/domains/desktop/utils/sender-avatar';
import { ProfilePhotoViewerModal } from '@/components/ProfilePhotoViewerModal';
import { evictStaleAvatars, prewarmAvatars } from '@/lib/avatarCache';
import type { Channel, User } from '@/types/api';
import { normalizeStatus } from '@/domains/users/utils/status';
import { ChannelFilesTab } from '@/components/Chat/files/ChannelFilesTab';
import { DeleteChatModal } from '@/components/Chat/DeleteChatModal';
import { ExportChatDialog } from '@/domains/export/components/export-chat-dialog';
import { useChatPrefsActions } from '@/domains/channels/hooks/use-chat-prefs-actions';
import { isMuted, MUTE_DURATIONS } from '@/domains/channels/utils/chat-prefs';
import { useVoiceChat } from '@/hooks/useVoiceChat';
import { isSystemChannel } from '@/utils/channel';
import { IconBell, IconBellOff, IconCheck, IconChevronLeft, IconChevronRight, IconClock, IconDownload, IconFlag, IconLoader, IconMaximize2, IconMessageSquare, IconMore, IconPhone, IconSearch, IconShieldAlert, IconShieldCheck, IconTrash, IconUserCheck, IconUserPlus } from '@cove-suite/icons';
import { ReportDialog } from '@/domains/reports/components/report-dialog';
import { canReportUser } from '@/domains/reports/utils/reports';
import { useChannelStore } from '@/store/store';
import { BotBadge } from '@/domains/bots/components/bot-badge';
import { BotProfileSection } from '@/domains/bots/components/bot-profile-section';
import type { BotCard } from '@/domains/bots/types/bots.types';
import { startBotChat } from '@/domains/bots/utils/start-bot-chat';
import { ActionLine, InfoLine } from '@/components/profile-lines';

interface UserProfileModalProps {
	userId: string | null;
	/** The name could not be resolved to an account (unknown, blocked, deleted or unlisted): shows a plain message instead of a profile. */
	notFound?: boolean;
	/** The chat the profile was opened from: the report is then also shown to that channel's admins. */
	channelId?: string;
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** The direct chat with this user, when the profile is opened from it: adds call, mute, search, shared content, export and delete. */
	dmChannel?: Channel;
	/** Opens the search box of the chat (the "search in chat" action). */
	onSearchInChat?: () => void;
	/** Scrolls the chat to a message (from the shared Links tab). */
	onJumpToMessage?: (messageId: string) => void;
	/** A chat with a bot was opened from this profile (its Message button); lets a host close itself. */
	onStartedChat?: (channelId: string) => void;
}

/**
 * The label under an action tile: always one line. Short labels fit; a long translation is cut with an ellipsis and
 * the full text stays available as a tooltip.
 */
export const TileLabel: React.FC<{ children: string }> = ({ children }) => (
	<span title={children} className="block w-full min-w-0 truncate text-center text-[11px] leading-4" data-testid="profile-tile-label">
		{children}
	</span>
);

export const UserProfileModal: React.FC<UserProfileModalProps> = ({
	userId: openedUserId,
	notFound,
	channelId,
	open,
	onOpenChange,
	dmChannel,
	onSearchInChat,
	onJumpToMessage,
	onStartedChat,
}) => {
	const { t } = useTranslation();
	const currentUser = useAuthStore((state) => state.user);
	const relationships = useAuthStore((state) => state.relationships);
	const incomingRequests = useAuthStore((state) => state.incomingRequests);
	const relationshipAction = useAuthStore((state) => state.relationshipAction);
	const openDirectMessage = useOpenDirectMessage();
	const prefs = useChatPrefsActions();
	const { startVoice, callsBlocked } = useVoiceChat();
	const liveDm = useChannelStore((state) => (dmChannel ? state.channels.find((c) => c.id === dmChannel.id) ?? dmChannel : undefined));

	// A sub-bot's "via @parent" link opens the parent bot's profile in place; it resets when another profile is opened.
	const [parentId, setParentId] = useState<{ from: string | null; id: string } | null>(null);
	const userId = parentId && parentId.from === openedUserId ? parentId.id : openedUserId;
	const [targetUser, setTargetUser] = useState<User | null>(null);
	const [isLoading, setIsLoading] = useState(false);
	const [activePhotoIndex, setActivePhotoIndex] = useState(0);
	const [actionLoading, setActionLoading] = useState(false);
	const [isFullscreenOpen, setIsFullscreenOpen] = useState(false);
	const [showReport, setShowReport] = useState(false);
	const [showExport, setShowExport] = useState(false);
	const [showDelete, setShowDelete] = useState(false);
	const [botCard, setBotCard] = useState<BotCard | null>(null);

	const isMe = currentUser?.id === userId;

	const relStatus = userId ? getRelationState(userId, relationships, incomingRequests) : 'none';

	useEffect(() => {
		if (!open || !userId) {
			// Clearing the previous profile when the modal closes.
			// eslint-disable-next-line react-hooks/set-state-in-effect
			setTargetUser(null);
			setActivePhotoIndex(0);
			setIsFullscreenOpen(false);
			return;
		}

		let isMounted = true;
		setIsLoading(true);
		apiGetUser(userId)
			.then((u) => {
				if (isMounted) {
					// Check if any previously cached avatars for this user were removed
					if (targetUser) {
						const prev = [
							...(targetUser.avatar_ids || []),
							...(targetUser.avatar_id ? [targetUser.avatar_id] : []),
						];
						const curr = [
							...(u.avatar_ids || []),
							...(u.avatar_id ? [u.avatar_id] : []),
						];
						evictStaleAvatars(curr, prev).catch(() => {});
					}
					const active = [
						...(u.avatar_ids || []),
						...(u.avatar_id ? [u.avatar_id] : []),
					];
					prewarmAvatars(active).catch(() => {});

					setTargetUser(u);
					setActivePhotoIndex(0);
				}
			})
			.catch((err) => {
				logger.error('Failed to load user profile', { error: String(err) });
			})
			.finally(() => {
				if (isMounted) setIsLoading(false);
			});

		return () => {
			isMounted = false;
		};
		// targetUser is only read to diff avatars of the previous profile; refetching on its change would loop.
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [userId, open]);

	// The server's own Cove account has no stored photo: its avatar id is a sentinel for the bundled brand icon (never fetched as a file).
	const rawPhotos: string[] = targetUser?.avatar_ids && targetUser.avatar_ids.length > 0
		? targetUser.avatar_ids
		: (targetUser?.avatar_id ? [targetUser.avatar_id] : []);
	const photos = rawPhotos.map((p) => (p === SYSTEM_AVATAR_ID ? '/cove-icon.svg' : p));

	const handlePrevPhoto = (e: React.MouseEvent) => {
		e.stopPropagation();
		setActivePhotoIndex((prev) => (prev > 0 ? prev - 1 : photos.length - 1));
	};

	const handleNextPhoto = (e: React.MouseEvent) => {
		e.stopPropagation();
		setActivePhotoIndex((prev) => (prev < photos.length - 1 ? prev + 1 : 0));
	};

	const handleAction = async (action: any) => {
		if (!userId) return;
		setActionLoading(true);
		try {
			await relationshipAction(userId, action);
		} catch (err) {
			logger.error(`Failed to execute ${action}`, { error: String(err) });
		} finally {
			setActionLoading(false);
		}
	};

	const handleStartDM = async () => {
		if (!userId) return;
		try {
			if (targetUser?.is_bot && !liveDm) {
				// Bots open their chat through the start endpoint: the server finds or creates the DM and tells the bot.
				const channelId = await startBotChat({ id: userId, username: targetUser.username });
				if (!channelId) return;
				const ch = useChannelStore.getState().channels.find((c) => c.id === channelId);
				if (ch) useChannelStore.getState().setActiveChannel(ch);
				onStartedChat?.(channelId);
			} else if (!liveDm) await openDirectMessage(userId);
			onOpenChange(false);
		} catch (err) {
			logger.error('Failed to start DM', { error: String(err) });
			if (targetUser?.is_remote) toast.error(err instanceof Error ? err.message : String(err));
		}
	};

	if (open && notFound && !userId) {
		return (
			<ModalShell open onOpenChange={onOpenChange} title={t('profile.not_found_title')} size="sm">
				<p className="px-6 py-8 text-center text-sm text-muted-foreground" data-testid="profile-not-found">
					{t('profile.not_found')}
				</p>
			</ModalShell>
		);
	}
	if (!open || !userId) return null;

	const currentPhotoId = photos[activePhotoIndex];
	const canFriend = !isMe && !targetUser?.is_remote;
	const username = (targetUser?.is_bot && botCard?.name) || targetUser?.username || t('profile.user_fallback');
	const statusKey = normalizeStatus(targetUser?.status);
	const muted = liveDm ? isMuted(liveDm) : false;
	const canCall = Boolean(liveDm) && !isMe && !targetUser?.is_remote && !isSystemChannel(liveDm as Channel);

	const tile = 'flex h-[60px] w-full min-w-0 flex-col items-center justify-center gap-1 rounded-xl bg-background px-1 text-xs font-medium text-link transition-colors hover:bg-hover disabled:opacity-50';

	return (
		<>
			<ModalShell
				open={open}
				onOpenChange={onOpenChange}
				title={t('profile.title')}
				size="md"
				chromeless
			>
				{/* Profile Banner: user-chosen colour, falls back to the theme primary */}
				<div
					style={{ backgroundColor: targetUser?.banner_color || 'hsl(var(--primary))' }}
					className="relative h-24 w-full transition-colors"
				/>

				<div className="-mt-12 flex flex-col gap-5 px-5 pb-6 sm:px-6">
					{/* Header: avatar, name, @username, status, bio */}
					<div className="flex flex-col items-center gap-1 text-center">
						<div className="group/avatar relative">
							<div
								onClick={() => currentPhotoId && setIsFullscreenOpen(true)}
								className={cn(
									'relative flex h-24 w-24 items-center justify-center overflow-hidden rounded-full border-4 border-card bg-muted',
									currentPhotoId && 'cursor-pointer',
								)}
								title={currentPhotoId ? t('profile.view_fullscreen') : undefined}
							>
								{isLoading ? (
									<IconLoader className="h-6 w-6 animate-spin text-muted-foreground" />
								) : currentPhotoId ? (
									<>
										<img
											src={currentPhotoId.startsWith('/') ? currentPhotoId : getFileUrl(currentPhotoId)}
											alt={targetUser?.username}
											className="h-full w-full object-cover transition-opacity duration-200"
										/>
										<div className="pointer-events-none absolute inset-0 flex items-center justify-center rounded-full bg-overlay/40 opacity-0 transition-opacity group-hover/avatar:opacity-100">
											<IconMaximize2 size={20} className="text-overlay-foreground" />
										</div>
									</>
								) : (
									<MinidenticonAvatar
										userId={targetUser?.id || ''}
										avatarId={targetUser?.avatar_id}
										size={96}
									/>
								)}

								{photos.length > 1 && (
									<>
										<IconButton
											label={t('profile.previous_photo')}
											tone="overlay"
											onClick={handlePrevPhoto}
											className="absolute start-1 top-1/2 z-10 h-6 w-6 -translate-y-1/2 rounded-full opacity-0 group-hover/avatar:opacity-100"
										>
											<IconChevronLeft size={14} className="rtl:rotate-180" />
										</IconButton>
										<IconButton
											label={t('profile.next_photo')}
											tone="overlay"
											onClick={handleNextPhoto}
											className="absolute end-1 top-1/2 z-10 h-6 w-6 -translate-y-1/2 rounded-full opacity-0 group-hover/avatar:opacity-100"
										>
											<IconChevronRight size={14} className="rtl:rotate-180" />
										</IconButton>
									</>
								)}
							</div>

							{/* Status indicator */}
							<div
								className={cn(
									'absolute bottom-1 end-1 h-4 w-4 rounded-full border-[3px] border-card',
									statusDotClass(targetUser?.status),
								)}
							/>
						</div>

						{/* Photo dots indicator */}
						{photos.length > 1 && (
							<div className="flex items-center gap-1.5 pt-1">
								{photos.map((_, idx) => (
									<button
										key={idx}
										type="button"
										aria-label={t('profile.photo_n', { n: idx + 1 })}
										onClick={() => setActivePhotoIndex(idx)}
										className={cn(
											'h-1.5 cursor-pointer rounded-full transition-all',
											activePhotoIndex === idx
												? 'w-4 bg-primary'
												: 'w-1.5 bg-muted-foreground/40 hover:bg-muted-foreground',
										)}
									/>
								))}
							</div>
						)}

						<div className="mt-2 flex max-w-full items-center justify-center gap-2">
							<h2 className="truncate text-xl font-semibold text-foreground">{username}</h2>
							{targetUser?.is_bot && (
								<BotBadge
									verified={targetUser.verified}
									parent={targetUser.parent_username}
									onParentClick={
										targetUser.parent_bot_id
											? () => setParentId({ from: openedUserId, id: targetUser.parent_bot_id as string })
											: undefined
									}
								/>
							)}
						</div>
						{targetUser?.is_bot && targetUser.verified && (
							<p className="text-xs text-muted-foreground" data-testid="profile-verified">
								{t('bots.verified_line')}
							</p>
						)}
						<p className={cn('text-sm', statusKey === 'online' ? 'text-success' : 'text-muted-foreground')} data-testid="profile-status">
							{t(`status.${statusKey}`)}
						</p>
						{targetUser?.custom_msg && (
							<p dir="auto" className="mt-1 max-w-full whitespace-pre-wrap break-words text-sm text-muted-foreground">
								{targetUser.custom_msg}
							</p>
						)}
					</div>

					{/* Action row: message, call, mute, search in chat, more */}
					{!isMe && (
						<div className="grid grid-flow-col auto-cols-fr gap-2" data-testid="profile-actions">
							<button type="button" onClick={handleStartDM} disabled={targetUser?.is_bot && botCard?.can_message === false} className={tile}>
								<IconMessageSquare size={20} />
								<TileLabel>{t('profile.message')}</TileLabel>
							</button>
							{canCall && liveDm && (
								<button
									type="button"
									onClick={() => {
										startVoice(liveDm.id);
										onOpenChange(false);
									}}
									aria-disabled={callsBlocked}
									className={cn(tile, callsBlocked && 'opacity-50')}
								>
									<IconPhone size={20} />
									<TileLabel>{t('profile.call_short')}</TileLabel>
								</button>
							)}
							{liveDm &&
								(muted ? (
									<button type="button" onClick={() => void prefs.mute(liveDm.id, null)} className={tile}>
										<IconBell size={20} />
										<TileLabel>{t('profile.unmute_short')}</TileLabel>
									</button>
								) : (
									<DropdownMenu>
										<DropdownMenuTrigger asChild>
											<button type="button" className={tile}>
												<IconBellOff size={20} />
												<TileLabel>{t('profile.mute_short')}</TileLabel>
											</button>
										</DropdownMenuTrigger>
										<DropdownMenuContent align="center">
											{MUTE_DURATIONS.map((d) => (
												<DropdownMenuItem key={d} onClick={() => void prefs.mute(liveDm.id, d)}>
													{t(`sidebar.mute_for.${d}`)}
												</DropdownMenuItem>
											))}
										</DropdownMenuContent>
									</DropdownMenu>
								))}
							{liveDm && onSearchInChat && (
								<button
									type="button"
									onClick={() => {
										onOpenChange(false);
										onSearchInChat();
									}}
									className={tile}
								>
									<IconSearch size={20} />
									<TileLabel>{t('profile.search_short')}</TileLabel>
								</button>
							)}
							{canFriend && (
								<DropdownMenu>
									<DropdownMenuTrigger asChild>
										<button type="button" className={tile} aria-label={t('profile.more')}>
											<IconMore size={20} />
											<TileLabel>{t('profile.more')}</TileLabel>
										</button>
									</DropdownMenuTrigger>
									<DropdownMenuContent align="end">
										{relStatus === 'friend' && (
											<DropdownMenuItem disabled={actionLoading} onClick={() => handleAction('remove')}>
												<IconUserCheck size={16} className="me-2 text-success" />
												{t('profile.remove_friend')}
											</DropdownMenuItem>
										)}
										{relStatus === 'requested' && (
											<DropdownMenuItem disabled={actionLoading} onClick={() => handleAction('cancel')}>
												<IconClock size={16} className="me-2 text-warning" />
												{t('profile.cancel_request')}
											</DropdownMenuItem>
										)}
										{relStatus === 'incoming' && (
											<DropdownMenuItem disabled={actionLoading} onClick={() => handleAction('accept')}>
												<IconCheck size={16} className="me-2 text-success" />
												{t('profile.accept_request')}
											</DropdownMenuItem>
										)}
										{relStatus === 'none' && (
											<DropdownMenuItem disabled={actionLoading} onClick={() => handleAction('request')}>
												<IconUserPlus size={16} className="me-2" />
												{t('profile.add_friend')}
											</DropdownMenuItem>
										)}
										{relStatus === 'blocked' && (
											<DropdownMenuItem disabled={actionLoading} onClick={() => handleAction('unblock')}>
												<IconShieldCheck size={16} className="me-2" />
												{t('profile.unblock')}
											</DropdownMenuItem>
										)}
									</DropdownMenuContent>
								</DropdownMenu>
							)}
						</div>
					)}

					{/* Info rows */}
					<GroupedSection title={t('profile.info')} tone="background">
						<InfoLine label={t('profile.username')}>
							<span dir="ltr">
								@{targetUser?.username || '…'}
								<span className="text-muted-foreground">
									{targetUser?.is_remote ? `@${targetUser.domain}` : ` ~${targetUser?.domain || 'localhost'}`}
								</span>
							</span>
						</InfoLine>
						<InfoLine label={t('profile.status')}>{t(`status.${statusKey}`)}</InfoLine>
					</GroupedSection>

					{targetUser?.is_bot && !isMe && <BotProfileSection botId={userId} onCard={setBotCard} />}

					{/* Shared content of the direct chat, inline */}
					{liveDm && (
						<section className="flex min-w-0 flex-col gap-1.5" data-testid="profile-shared">
							<h3 className="px-4 text-xs font-medium uppercase tracking-wide text-muted-foreground">{t('profile.shared')}</h3>
							<ChannelFilesTab
								channelId={liveDm.id}
								memberNames={liveDm.member_names}
								filters={['media', 'files', 'links', 'gifs']}
								onJumpToMessage={
									onJumpToMessage &&
									((id) => {
										onOpenChange(false);
										onJumpToMessage(id);
									})
								}
							/>
						</section>
					)}

					{/* Further actions: export chat, report, block, delete chat */}
					{!isMe && (
						<GroupedSection title={t('profile.actions')} tone="background">
							{liveDm && (
								<ActionLine icon={<IconDownload size={18} />} onClick={() => setShowExport(true)} testId="export-chat-item">
									{t('export.menu_item')}
								</ActionLine>
							)}
							{canReportUser(userId, currentUser?.id, userId.startsWith('system:')) && (
								<ActionLine icon={<IconFlag size={18} />} onClick={() => setShowReport(true)} testId="report-user" destructive>
									{t('reports.report_user')}
								</ActionLine>
							)}
							{relStatus === 'blocked' ? (
								<ActionLine icon={<IconShieldCheck size={18} />} disabled={actionLoading} onClick={() => handleAction('unblock')}>
									{t('profile.unblock')}
								</ActionLine>
							) : (
								<ActionLine icon={<IconShieldAlert size={18} />} disabled={actionLoading} onClick={() => handleAction('block')} destructive>
									{t('profile.block')}
								</ActionLine>
							)}
							{liveDm && (
								<ActionLine icon={<IconTrash size={18} />} onClick={() => setShowDelete(true)} testId="delete-chat-item" destructive>
									{t('profile.delete_chat')}
								</ActionLine>
							)}
						</GroupedSection>
					)}
				</div>
			</ModalShell>

			{showExport && liveDm && <ExportChatDialog channel={liveDm} open onOpenChange={setShowExport} />}
			{showDelete && liveDm && (
				<DeleteChatModal
					channel={liveDm}
					isOpen
					onClose={() => setShowDelete(false)}
					onDeleted={() => onOpenChange(false)}
				/>
			)}

			{showReport && userId && (
				<ReportDialog target={{ kind: 'user', userId, channel: channelId ? useChannelStore.getState().channels.find((c) => c.id === channelId) : undefined }} onOpenChange={setShowReport} />
			)}
			<ProfilePhotoViewerModal
				open={isFullscreenOpen}
				onOpenChange={setIsFullscreenOpen}
				photos={photos}
				initialIndex={activePhotoIndex}
				username={targetUser?.username}
			/>
		</>
	);
};

export default UserProfileModal;
