import { lazy, Suspense, useState, Profiler } from 'react';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { statusDotClass } from '@/domains/users/utils/status';
import { logProfiler } from '@/utils/profiler';

import { Avatar, ChannelInitialsAvatar, SavedAvatar } from '../Avatar';
import {
	Search,
	SlidersHorizontal,
	X,
	ChevronLeft,
	Users,
	Phone,
	PhoneCall,
	PhoneOff,
	UserPlus,
	Check,
	Clock,
	Loader2,
	Drama,
	FolderOpen,
} from 'lucide-react';
import { type Channel } from '@/types/api';
import {
	getChannelDisplayName,
	useAppStore,
	useAuthStore,
	useChannelStore,
	useWhisperStore,
} from '@/store/store';
const GroupSettingsModal = lazy(() => import('./GroupSettingsModal').then((m) => ({ default: m.GroupSettingsModal })));
import { ChannelInfoModal } from './ChannelInfoModal';
import { SavedChatMenu } from './SavedChatMenu';
import { isDirectMessage, isSavedChannel, isSystemChannel } from '@/utils/channel';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { isAdmin } from '@/utils/role';
import { useVoiceChat } from '@/hooks/useVoiceChat';
import { useTranslation } from 'react-i18next';
import { useVoiceStore } from '@/store/voiceStore';

import { UserProfileModal } from '../UserProfileModal';
import { getFileUrl } from '@/api/client';
import { BotChatMenu } from '@/domains/bots/components/bot-chat-menu';
import { RemoteBadge, SharedBadge } from '@/domains/federation/components/remote-badge';
import { otherServers } from '@/domains/federation/utils/federation';
import { normalizeStatus } from '@/domains/users/utils/status';

interface ChatTopbarProps {
	channel: Channel;
	currentUserId: string;
	searchQuery: string;
	onSearchChange: (query: string) => void;
	/** The search filter panel (sender, dates, has) is open. */
	filtersOpen?: boolean;
	onToggleFilters?: () => void;
	/** How many filters besides the text are set, shown on the filter button. */
	activeFilterCount?: number;
	/** The search box was closed: the owner resets the query and filters. */
	onSearchClose?: () => void;
	/** Scrolls the chat to a message (from the channel info Links tab). */
	onJumpToMessage?: (messageId: string) => void;
}

export const ChatTopbar: React.FC<ChatTopbarProps> = ({
	channel,
	currentUserId: propUserId,
	searchQuery,
	onSearchChange,
	filtersOpen = false,
	onToggleFilters,
	activeFilterCount = 0,
	onSearchClose,
	onJumpToMessage,
}) => {
	const [showSettings, setShowSettings] = useState(false);
	const [showUserProfile, setShowUserProfile] = useState(false);
	const [showChannelInfo, setShowChannelInfo] = useState(false);
	const [isSearching, setIsSearching] = useState(false);

	const authUserId = useAuthStore((state) => state.user?.id);
	const currentUserId = authUserId || propUserId;

	// Use reactive channel from store if available
	const liveChannel = useChannelStore(
		(state) => state.channels.find((c) => c.id === channel.id),
	) || channel;

	const isDM = isDirectMessage(liveChannel);
	const isSaved = isSavedChannel(liveChannel);
	const otherMemberId =
		liveChannel.members.find((m) => m !== currentUserId) ||
		liveChannel.members[0] ||
		liveChannel.id;

	const otherStatus = liveChannel.member_statuses?.[otherMemberId] || 'offline';

	// Only show settings icon for admins/owners of group channels
	const canManage = !isDM && !isSaved && isAdmin(liveChannel.user_role);
	// A DM with a bot gets its own menu: clear history, remove the conversation, block.
	const isBotDM = isDM && liveChannel.member_bots?.[otherMemberId] === true;

	const relationships = useAuthStore((state) => state.relationships);
	const incomingRequests = useAuthStore((state) => state.incomingRequests);
	const relationshipAction = useAuthStore((state) => state.relationshipAction);
	const [isSendingFriendReq, setIsSendingFriendReq] = useState(false);

	const outgoingRel = relationships.find((r) => r.to_user_id === otherMemberId);
	const incomingReq = incomingRequests.find((r) => r.from_user_id === otherMemberId);
	const isFriend = outgoingRel?.type === 'friend';
	const isRequested = outgoingRel?.type === 'requested';
	const isBlocked = outgoingRel?.type === 'blocked';
	// A conversation with another server has no calls, whisper or friendships.
	const remoteDomain = liveChannel.federated_domain;
	const sharedWith = otherServers(liveChannel);
	const canAddFriend = isDM && !remoteDomain && otherMemberId !== currentUserId && !isFriend && !isBlocked;

	const isMobile = useMediaQuery('(max-width: 768px)');
	const searchOpen = isSearching || Boolean(searchQuery) || filtersOpen;
	// On a phone the open search box takes over the whole header: title and the other buttons step aside.
	const searchTakesOver = isMobile && searchOpen;
	const isRightSidebarOpen = useAppStore((state) => state.isRightSidebarOpen);
	const setRightSidebarOpen = useAppStore((state) => state.setRightSidebarOpen);
	const setActiveChannel = useChannelStore((state) => state.setActiveChannel);

	const { t } = useTranslation();
	const dmSubtitle = t(`status.${normalizeStatus(otherStatus)}`);
	const { startVoice, stopVoice, callsBlocked } = useVoiceChat();
	const isActive = useVoiceStore(
		(state) => state.isActive && state.activeChannelId === liveChannel.id,
	);
	const channelParticipants = useVoiceStore(
		(state) => state.participants[liveChannel.id],
	);
	const participantCount = channelParticipants?.length ?? 0;
	const hasOngoingCall = participantCount > 0;

	const isWhisperModeActive = useWhisperStore((state) => state.isWhisperModeActive);
	const whisperPeerId = useWhisperStore((state) => state.whisperPeerId);
	const whisperSession = useWhisperStore((state) => state.activeSession);
	const incomingInvite = useWhisperStore((state) => state.incomingInvite);
	const acceptInvite = useWhisperStore((state) => state.acceptInvite);
	const isWhisperActiveHere = isWhisperModeActive && whisperPeerId === otherMemberId;
	const hasSessionForPeer = Boolean(whisperSession && whisperSession.peerId === otherMemberId);
	const hasIncomingInviteForPeer = Boolean(incomingInvite && incomingInvite.initiatorId === otherMemberId);

	return (
		<Profiler id="ChatTopbar" onRender={logProfiler}>
			<div className="desktop-drag flex items-center justify-between gap-1 px-2 sm:px-4 h-12 border-b border-border shrink-0 relative z-10 bg-background">
				<div className={searchTakesOver ? 'hidden' : 'flex items-center gap-2 min-w-0 flex-1'}>
					{isMobile && (
						<button
							onClick={() => setActiveChannel(null)}
							className="p-1 -ms-2 text-muted-foreground hover:text-foreground active:scale-95 transition-transform"
						>
							<ChevronLeft size={26} className="rtl:rotate-180" />
						</button>
					)}
					<div className="flex items-center gap-3 min-w-0">
						{isDM ? (
							<button
								type="button"
								onClick={() => setShowUserProfile(true)}
								className="flex items-center gap-3 text-start hover:opacity-85 transition min-w-0 cursor-pointer group"
								title={t('topbar.view_profile')}
							>
								<div className="relative shrink-0 pointer-events-none">
									<Avatar
										userId={otherMemberId}
										avatarId={liveChannel.member_avatars?.[otherMemberId]}
										size={30}
									/>
									<div
										className={`absolute -bottom-0.5 -end-0.5 w-3 h-3 rounded-full border-[2px] border-background z-10 ${statusDotClass(otherStatus)}`}
									/>
								</div>
								<div className="flex flex-col min-w-0 pointer-events-none">
									<div className="text-[15px] font-bold text-foreground leading-tight truncate">
										<EmojiText text={getChannelDisplayName(liveChannel, currentUserId)} em={1.25} />
									</div>
									<div className="text-[12px] text-muted-foreground leading-tight mt-0.5 truncate">
										{remoteDomain ? <RemoteBadge domain={remoteDomain} /> : dmSubtitle}
									</div>
								</div>
							</button>
						) : isSaved ? (
							<div className="pointer-events-none flex min-w-0 items-center gap-3">
								<SavedAvatar size={30} />
								<div className="truncate text-[15px] font-bold leading-tight text-foreground">
									{t('savedMessages.title')}
								</div>
							</div>
						) : (
							<button
								type="button"
								onClick={() => setShowChannelInfo(true)}
								className="flex items-center gap-3 text-start hover:opacity-85 transition min-w-0 cursor-pointer group"
								title={t('topbar.view_channel_info')}
							>
								{liveChannel.avatar_id ? (
									<div className="w-[30px] h-[30px] rounded-full overflow-hidden bg-secondary border border-border/40 shrink-0 pointer-events-none">
										<img
											src={getFileUrl(liveChannel.avatar_id)}
											alt={liveChannel.name}
											className="w-full h-full object-cover"
											draggable={false}
										/>
									</div>
								) : (
									<ChannelInitialsAvatar id={liveChannel.id} name={liveChannel.name} size={30} />
								)}
								<div className="flex flex-col min-w-0 pointer-events-none">
									<div
										className="text-[15px] font-bold text-foreground leading-tight truncate"
										title={liveChannel.name}
									>
										<EmojiText text={getChannelDisplayName(liveChannel, currentUserId)} em={1.25} />
									</div>
									<div
										className="text-[12px] text-muted-foreground leading-tight truncate max-w-[200px] sm:max-w-xs md:max-w-md mt-0.5"
										// The description is user text: its own direction decides which end truncates and where punctuation sits.
										dir={liveChannel.description ? 'auto' : undefined}
										title={liveChannel.description || undefined}
									>
										{remoteDomain ? (
											<RemoteBadge domain={remoteDomain} className="me-1.5" />
										) : (
											sharedWith.length > 0 && <SharedBadge domains={sharedWith} className="me-1.5" />
										)}
										{liveChannel.description
											? liveChannel.description
											: t('chat.members', { count: liveChannel.members?.length ?? 0 })}
									</div>
								</div>
							</button>
						)}
					</div>
				</div>
				<div className={`flex items-center gap-0.5 sm:gap-1.5 text-muted-foreground ${searchTakesOver ? 'min-w-0 flex-1' : 'shrink-0'}`}>
					{/* Add Friend button if DM and not friends */}
					{canAddFriend && !searchTakesOver && (
						isRequested ? (
							<div
								className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center text-muted-foreground select-none"
								title={t('topbar.friend_pending')}
							>
								<Clock size={20} className="text-warning opacity-80" />
							</div>
						) : incomingReq ? (
							<button
								type="button"
								disabled={isSendingFriendReq}
								onClick={async () => {
									setIsSendingFriendReq(true);
									try {
										await relationshipAction(otherMemberId, 'accept');
									} catch (err) {
										console.error('Failed to accept friend request', err);
									} finally {
										setIsSendingFriendReq(false);
									}
								}}
								className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 hover:text-success text-success transition-colors cursor-pointer"
								title={t('topbar.accept_friend')}
							>
								{isSendingFriendReq ? (
									<Loader2 size={20} className="animate-spin" />
								) : (
									<Check size={20} />
								)}
							</button>
						) : (
							<button
								type="button"
								disabled={isSendingFriendReq}
								onClick={async () => {
									setIsSendingFriendReq(true);
									try {
										await relationshipAction(otherMemberId, 'request');
									} catch (err) {
										console.error('Failed to send friend request', err);
									} finally {
										setIsSendingFriendReq(false);
									}
								}}
								className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 hover:text-foreground text-muted-foreground transition-colors cursor-pointer"
								title={t('topbar.add_friend')}
							>
								{isSendingFriendReq ? (
									<Loader2 size={20} className="animate-spin" />
								) : (
									<UserPlus size={20} className="opacity-70 hover:opacity-100 transition-opacity" />
								)}
							</button>
						)
					)}

					{/* Search button / input */}
					{searchOpen ? (
						<div className={`flex items-center bg-secondary/60 rounded-lg px-2.5 h-9 ring-1 ring-primary/20 transition-all duration-200 ${searchTakesOver ? 'w-full' : 'w-44 sm:w-64 md:w-72'}`}>
							<button
								type="button"
								onClick={() => {
									if (!searchQuery && !filtersOpen) setIsSearching(false);
								}}
								className="hover:text-foreground text-primary transition-colors p-1"
								title={t('topbar.search')}
							>
								<Search size={18} />
							</button>
							<input
								autoFocus
								type="text"
								placeholder={t('topbar.search_placeholder')}
								value={searchQuery}
								onChange={(e) => onSearchChange(e.target.value)}
								onKeyDown={(e) => {
									if (e.key === 'Escape') {
										onSearchChange('');
										setIsSearching(false);
										onSearchClose?.();
									}
								}}
								className="bg-transparent border-none outline-none text-sm w-full ms-1 text-foreground placeholder:text-muted-foreground/50"
								onBlur={() => {
									if (!searchQuery && !filtersOpen) setIsSearching(false);
								}}
							/>
							{onToggleFilters && (
								<button
									type="button"
									// Keeps the focus in the search box, so its blur does not close the box before the click lands.
									onMouseDown={(e) => e.preventDefault()}
									onClick={onToggleFilters}
									aria-pressed={filtersOpen}
									aria-label={t('chat_search.filters')}
									title={t('chat_search.filters')}
									className={`relative p-1 hover:text-foreground ${filtersOpen || activeFilterCount ? 'text-primary' : 'text-muted-foreground'}`}
								>
									<SlidersHorizontal size={15} />
									{activeFilterCount > 0 && (
										<span className="absolute -end-0.5 -top-0.5 flex h-3.5 min-w-3.5 items-center justify-center rounded-full bg-primary px-0.5 text-[9px] font-bold leading-none text-primary-foreground">
											{activeFilterCount}
										</span>
									)}
								</button>
							)}
							<button
								type="button"
								onClick={() => {
									if (searchQuery) {
										onSearchChange('');
									} else {
										setIsSearching(false);
										onSearchClose?.();
									}
								}}
								aria-label={t('common.close')}
								className="p-1 hover:text-foreground text-muted-foreground"
							>
								<X size={14} />
							</button>
						</div>
					) : (
						<button
							type="button"
							onClick={() => setIsSearching(true)}
							className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
							title={t('topbar.search')}
						>
							<Search size={20} className="opacity-70 hover:opacity-100" />
						</button>
					)}

					<div className={searchTakesOver ? 'hidden' : 'contents'}>
					{isDM && (
						<button
							type="button"
							onClick={() => setShowChannelInfo(true)}
							className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
							title={t('topbar.shared_files')}
							aria-label={t('topbar.shared_files')}
							data-testid="dm-shared-files"
						>
							<FolderOpen size={20} className="opacity-70 hover:opacity-100" />
						</button>
					)}

					{isDM && !remoteDomain && otherMemberId !== currentUserId && (
						<button
							type="button"
							onClick={async () => {
								if (!isFriend) return;
								if (hasIncomingInviteForPeer && incomingInvite) {
									await acceptInvite(incomingInvite);
									return;
								}
								if (isWhisperActiveHere) {
									useWhisperStore.getState().exitWhisperMode();
									return;
								}
								if (hasSessionForPeer) {
									useWhisperStore.getState().enterWhisperMode(otherMemberId);
									return;
								}
								const peerName = getChannelDisplayName(liveChannel, currentUserId);
								const loaded = await useWhisperStore.getState().loadSessionForPeer(otherMemberId, peerName);
								if (!loaded) {
									useWhisperStore.getState().openStartModal(otherMemberId, peerName);
								}
							}}
							disabled={!isFriend}
							className={`relative w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg transition-all cursor-pointer ${
								!isFriend
									? 'opacity-40 cursor-not-allowed text-muted-foreground'
									: hasIncomingInviteForPeer
									? 'bg-primary/20 text-primary border border-primary/50 hover:bg-primary/30 shadow-sm'
									: isWhisperActiveHere
									? 'bg-foreground/15 text-foreground border border-foreground/30 hover:bg-foreground/20 shadow-sm'
									: hasSessionForPeer
									? 'text-foreground/90 hover:bg-secondary/60'
									: 'hover:bg-secondary/60 text-muted-foreground hover:text-foreground'
							}`}
							title={
								!isFriend
									? t('topbar.whisper_need_friend')
									: hasIncomingInviteForPeer
									? t('topbar.whisper_incoming', { name: incomingInvite?.initiatorUsername })
									: isWhisperActiveHere
									? t('topbar.whisper_exit')
									: hasSessionForPeer
									? t('topbar.whisper_enter')
									: t('topbar.whisper_start')
							}
						>
							<Drama size={19} className={isWhisperActiveHere || hasIncomingInviteForPeer ? 'text-current' : 'opacity-80 hover:opacity-100'} />
							{hasIncomingInviteForPeer && (
								<span className="absolute top-1 end-1 w-2 h-2 rounded-full bg-primary ring-2 ring-background" />
							)}
						</button>
					)}

					{isMobile && !isDM && !isSaved && (
						<button
							type="button"
							onClick={() => setRightSidebarOpen(!isRightSidebarOpen)}
							className={`w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 hover:text-foreground transition-colors cursor-pointer ${
								isRightSidebarOpen ? 'text-primary bg-primary/10' : 'text-muted-foreground'
							}`}
							title={t('topbar.show_members')}
						>
							<Users size={20} />
						</button>
					)}

					{isBotDM && (
						<BotChatMenu channel={liveChannel} botId={otherMemberId} botName={liveChannel.member_names?.[otherMemberId] ?? ''} />
					)}

					{isSaved && <SavedChatMenu channel={liveChannel} />}

					{canManage && (
						<button
							type="button"
							onClick={() => setShowSettings(true)}
							className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
							title={t('topbar.channel_settings')}
						>
							<SlidersHorizontal
								size={20}
								className="opacity-80 hover:opacity-100"
							/>
						</button>
					)}

					{/* Call Status / Action Button (Clean unboxed icon with color) */}
					{isSaved || isSystemChannel(liveChannel) || sharedWith.length > 0 ? null : isActive ? (
						<button
							type="button"
							onClick={() => stopVoice()}
							className="w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg text-success hover:text-destructive hover:bg-secondary/60 transition-colors cursor-pointer group"
							title={t('topbar.voice_disconnect')}
						>
							<PhoneCall size={18} className="animate-pulse group-hover:hidden" />
							<PhoneOff size={18} className="hidden group-hover:block" />
						</button>
					) : hasOngoingCall ? (
						<button
							type="button"
							onClick={() => startVoice(liveChannel.id)}
							aria-disabled={callsBlocked}
							className={`relative w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg text-success hover:bg-secondary/60 transition-colors animate-in fade-in ${callsBlocked ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'}`}
							title={callsBlocked ? t('calls.nativeRequiredTitle') : t('topbar.voice_join', { count: participantCount })}
						>
							<PhoneCall size={18} className="animate-pulse" />
							<span className="absolute -top-1 -end-1 min-w-4 h-4 px-1 rounded-full bg-success text-success-foreground text-[10px] font-bold flex items-center justify-center border-2 border-background tabular-nums">
								{participantCount}
							</span>
						</button>
					) : (
						<button
							type="button"
							onClick={() => startVoice(liveChannel.id)}
							aria-disabled={callsBlocked}
							className={`w-8 h-8 sm:w-9 sm:h-9 flex items-center justify-center rounded-lg hover:bg-secondary/60 text-muted-foreground hover:text-foreground transition-colors ${callsBlocked ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'}`}
							title={callsBlocked ? t('calls.nativeRequiredTitle') : t('topbar.voice_start')}
						>
							<Phone size={18} className="opacity-80 hover:opacity-100" />
						</button>
					)}
					</div>
				</div>

				{showSettings && (
					<Suspense fallback={null}>
						<GroupSettingsModal
							channel={liveChannel}
							onClose={() => setShowSettings(false)}
						/>
					</Suspense>
				)}

				{showUserProfile && (
					<UserProfileModal
						userId={otherMemberId}
						open={showUserProfile}
						onOpenChange={setShowUserProfile}
					/>
				)}

				{showChannelInfo && (
					<ChannelInfoModal
						channel={liveChannel}
						open={showChannelInfo}
						onOpenChange={setShowChannelInfo}
						onOpenSettings={() => setShowSettings(true)}
						onJumpToMessage={onJumpToMessage}
						initialTab={isDM ? 'files' : 'info'}
					/>
				)}
			</div>
		</Profiler>
	);
};

(ChatTopbar as any).whyDidYouRender = true;
