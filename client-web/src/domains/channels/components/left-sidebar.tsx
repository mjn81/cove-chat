import { lazy, Suspense, useCallback, useEffect, useMemo, useState } from 'react';
import { IconArchive, IconChevronLeft } from '@cove/icons';
import { useTranslation } from 'react-i18next';
import { motion } from 'framer-motion';
import { toast } from 'sonner';

import { ScrollArea } from '@/components/ui/scroll-area';
import { CountBadge } from '@/components/ui/count-badge';
import { EmptyState } from '@/components/empty-state';
import { EmptyConversationsDoodle } from '@/components/doodles';
import { NavStrip } from '@/components/Layout/NavStrip';
import { ConversationSearchDialog } from './conversation-search-dialog';
import { DeleteChatModal } from '@/components/Chat/DeleteChatModal';
import { UserProfileModal } from '@/components/UserProfileModal';
// Opened on demand; kept out of the first bundle (settings alone pulls in admin, themes, the date picker and the image cropper).
const NewChannelModal = lazy(() => import('@/components/NewChannelModal'));
const SettingsModal = lazy(() => import('@/components/SettingsModal'));
import { SidebarUserFooter } from '@/domains/users/components/sidebar-user-footer';
import { CollapsedVoiceButton, VoiceConnectedBar } from '@/domains/voice/components/voice-connected';
import { UpdateEntry } from '@/domains/desktop/components/update-entry';
import { clearSettingsDeepLink, readSettingsDeepLink } from '@/lib/settings-deep-link';
import type { SettingsTab } from '@/components/SettingsModal/types';
import { useAppStore, useAuthStore, useChannelStore, getChannelDisplayName } from '@/store/store';
import { useVoiceStore } from '@/store/voiceStore';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { isDirectMessage } from '@/utils/channel';
import { cn } from '@/lib/utils';
import type { Channel } from '@/types/api';
import { useArchivedView } from '../hooks/use-archived-view';
import { useSidebarChannels } from '../hooks/use-sidebar-channels';
import { archivedChats, archivedUnread, pinnedChats } from '../utils/chat-prefs';
import { ChannelRow } from './channel-row';
import { ExploreChannels } from './explore-channels';
import { SidebarActions } from './sidebar-actions';
import { JoinWithLinkDialog } from './join-with-link-dialog';
import { SidebarHeader } from './sidebar-header';

interface LeftSidebarProps {
	isCollapsed?: boolean;
	onToggleCollapse?: () => void;
}

/** More rows than this and the list stops animating reorders (see the row wrapper below). */
const MAX_ANIMATED_ROWS = 80;

const PlainRow = ({ children, className }: { children: React.ReactNode; className?: string }) => <div className={className}>{children}</div>;

/**
 * The conversation sidebar: header, search/new buttons, the filtered
 * conversation list (plus public-channel discovery while searching), the
 * active voice call and the user footer. Owns the modals it can open.
 */
export default function LeftSidebar({ isCollapsed = false, onToggleCollapse }: LeftSidebarProps) {
	const { t } = useTranslation();
	const isMobile = useMediaQuery('(max-width: 768px)');

	const user = useAuthStore((s) => s.user);
	const logout = useAuthStore((s) => s.logout);
	const relationships = useAuthStore((s) => s.relationships);
	const channels = useChannelStore((s) => s.channels);
	const activeChannelId = useChannelStore((s) => s.activeChannel?.id);
	const setActiveChannel = useChannelStore((s) => s.setActiveChannel);
	const openSavedMessages = useChannelStore((s) => s.openSavedMessages);
	const appVersion = useAppStore((s) => s.appVersion);
	const fetchVersion = useAppStore((s) => s.fetchVersion);
	const wsState = useAppStore((s) => s.wsState);
	const activeTab = useAppStore((s) => s.sidebarTab);
	const setActiveTab = useAppStore((s) => s.setSidebarTab);
	const isVoiceActive = useVoiceStore((s) => s.isActive);
	const activeVoiceChannelId = useVoiceStore((s) => s.activeChannelId);
	const ping = useVoiceStore((s) => s.ping);

	// The "Archived" view replaces the main list until the user goes back (or the last archived chat leaves it).
	const archivedCount = useMemo(() => archivedChats(channels).length, [channels]);
	const { showArchived, setShowArchived } = useArchivedView(archivedCount);
	const {
		search,
		isLoading,
		visibleChannels,
		joinableChannels,
		isExploring,
		isJoining,
		joinChannel,
	} = useSidebarChannels(activeTab, showArchived ? 'archived' : 'main');
	const archivedUnreadCount = useMemo(() => archivedUnread(channels), [channels]);
	const pinnedIds = useMemo(() => pinnedChats(channels).map((c) => c.id), [channels]);

	const [showNewChannel, setShowNewChannel] = useState(false);
	// A link such as /?settings=admin (sent by the server's update notice) opens that Settings tab on load.
	const [deepLinkTab] = useState(() => readSettingsDeepLink());
	const [showSettings, setShowSettings] = useState(deepLinkTab !== null);
	const [settingsTab, setSettingsTab] = useState<SettingsTab>(deepLinkTab ?? 'account');
	useEffect(() => clearSettingsDeepLink(), []);
	const [showSearchDialog, setShowSearchDialog] = useState(false);
	const [showJoinLink, setShowJoinLink] = useState(false);
	const [deleteDmTarget, setDeleteDmTarget] = useState<Channel | null>(null);
	const [selectedProfileUserId, setSelectedProfileUserId] = useState<string | null>(null);

	const activeVoiceChannel = channels.find((c) => c.id === activeVoiceChannelId);
	const activeVoiceChannelName = activeVoiceChannel
		? getChannelDisplayName(activeVoiceChannel, user?.id ?? '')
		: t('sidebar.voice_default_name');

	const handleSelectChannel = useCallback((ch: Channel) => setActiveChannel(ch), [setActiveChannel]);
	const handleDeleteDM = useCallback((ch: Channel) => setDeleteDmTarget(ch), []);
	const handleViewProfile = useCallback((userId: string) => setSelectedProfileUserId(userId), []);
	const openNewChannel = useCallback(() => setShowNewChannel(true), []);

	useEffect(() => {
		fetchVersion();
	}, [fetchVersion]);

	// Ctrl/Cmd+K toggles the global conversation search.
	useEffect(() => {
		const handleKeyDown = (e: KeyboardEvent) => {
			if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
				e.preventDefault();
				setShowSearchDialog((prev) => !prev);
			}
		};
		window.addEventListener('keydown', handleKeyDown);
		return () => window.removeEventListener('keydown', handleKeyDown);
	}, []);

	return (
		<div className="flex h-full w-full min-w-0 flex-col overflow-hidden bg-popover">
			<SidebarHeader
				isCollapsed={isCollapsed}
				canCollapse={!isMobile}
				onToggleCollapse={onToggleCollapse}
				appVersion={appVersion}
				wsState={wsState}
			/>

			{isMobile && (
				<NavStrip activeTab={activeTab} onChange={setActiveTab} orientation="horizontal" />
			)}

			<SidebarActions
				isCollapsed={isCollapsed}
				onOpenSearch={() => setShowSearchDialog(true)}
				onNewConversation={openNewChannel}
				onJoinWithLink={() => setShowJoinLink(true)}
			/>

			<ScrollArea className="min-h-0 w-full flex-1">
				{isLoading ? (
					<div className="flex justify-center py-4">
						<span className="spinner" />
					</div>
				) : (
					<div className="pb-4">
						<div
							className={cn(
								'mt-2 flex flex-col gap-0.5',
								isCollapsed ? 'items-center px-1' : 'px-2',
							)}
						>
							{showArchived && !isCollapsed && (
								<button
									type="button"
									onClick={() => setShowArchived(false)}
									className="mb-1 flex w-full items-center gap-2 rounded-md px-2 py-2 text-start text-sm font-semibold text-foreground hover:bg-accent/50"
								>
									<IconChevronLeft className="h-4 w-4 rtl:rotate-180" />
									<span>{t('sidebar.archived')}</span>
								</button>
							)}
							{!showArchived && !search && archivedCount > 0 && (
								<button
									type="button"
									onClick={() => setShowArchived(true)}
									title={t('sidebar.archived_count', { count: archivedCount })}
									aria-label={t('sidebar.archived_count', { count: archivedCount })}
									className={cn(
										'flex w-full items-center rounded-md text-muted-foreground transition-colors hover:bg-accent/50 hover:text-foreground',
										isCollapsed ? 'justify-center p-1.5' : 'gap-3 px-2 py-2',
									)}
								>
									<span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-secondary">
										<IconArchive className="h-5 w-5" />
									</span>
									{!isCollapsed && (
										<>
											<span className="min-w-0 flex-1 truncate text-start text-[14px] font-medium">
												{t('sidebar.archived_count', { count: archivedCount })}
											</span>
											{archivedUnreadCount > 0 && (
<CountBadge count={archivedUnreadCount} tone="muted" />
											)}
										</>
									)}
								</button>
							)}
							{visibleChannels.map((ch) => {
								// Every row measures itself on each change so it can glide to its new place; with hundreds of chats
								// that costs more than the glide is worth, so a long list reorders without the animation.
								const Row = visibleChannels.length > MAX_ANIMATED_ROWS ? PlainRow : motion.div;
								const isDM = isDirectMessage(ch);
								const otherId = isDM ? ch.members.find((m) => m !== user?.id) || ch.id : null;
								const isBlocked =
									isDM &&
									relationships.some((r) => r.to_user_id === otherId && r.type === 'blocked');
								return (
									<Row
										key={ch.id}
										{...(Row === PlainRow ? {} : { layout: 'position', transition: { type: 'spring', stiffness: 350, damping: 30, mass: 0.8 } })}
										className={isCollapsed ? 'flex w-full justify-center' : 'w-full'}
									>
										<ChannelRow
											ch={ch}
											isGroup={!isDM}
											user={user}
											isActive={activeChannelId === ch.id}
											isBlocked={isBlocked}
											isCollapsed={isCollapsed}
											onSelect={handleSelectChannel}
											onDeleteDM={handleDeleteDM}
											onViewProfile={handleViewProfile}
											canMoveUp={pinnedIds.indexOf(ch.id) > 0}
											canMoveDown={
												pinnedIds.indexOf(ch.id) >= 0 && pinnedIds.indexOf(ch.id) < pinnedIds.length - 1
											}
										/>
									</Row>
								);
							})}
						</div>

						{visibleChannels.length === 0 && !search && (
							isCollapsed ? (
								<div className="mt-6 px-4 text-center text-xs text-muted-foreground">{t('sidebar.empty_collapsed')}</div>
							) : (
								<EmptyState
									illustration={EmptyConversationsDoodle}
									surface="popover"
									title={t('sidebar.empty_title')}
									description={t('sidebar.empty_hint')}
									className="mt-2"
								/>
							)
						)}

						{search && (
							<ExploreChannels
								channels={joinableChannels}
								isLoading={isExploring}
								joiningId={isJoining}
								onJoin={joinChannel}
							/>
						)}
					</div>
				)}
			</ScrollArea>

			{isVoiceActive && !isCollapsed && (
				<VoiceConnectedBar ping={ping} channelName={activeVoiceChannelName} />
			)}

			{/* Own row between the call bar and the profile card, so both can show at once without overlapping. */}
			<UpdateEntry collapsed={isCollapsed} />

			<SidebarUserFooter
				user={user}
				isCollapsed={isCollapsed}
				onViewProfile={handleViewProfile}
				onOpenSettings={() => {
					setSettingsTab('account');
					setShowSettings(true);
				}}
				onOpenSaved={() => {
					openSavedMessages().catch((err) => {
						console.error('Failed to open Saved Messages:', err);
						toast.error(t('savedMessages.failed'));
					});
				}}
				onLogout={logout}
				collapsedExtra={
					isVoiceActive ? (
						<CollapsedVoiceButton ping={ping} channelName={activeVoiceChannelName} />
					) : undefined
				}
			/>

			<Suspense fallback={null}>
				<JoinWithLinkDialog open={showJoinLink} onOpenChange={setShowJoinLink} />
				{showNewChannel && <NewChannelModal onClose={() => setShowNewChannel(false)} />}
				{showSettings && <SettingsModal initialTab={settingsTab} onClose={() => setShowSettings(false)} />}
			</Suspense>
			{deleteDmTarget && (
				<DeleteChatModal
					channel={deleteDmTarget}
					isOpen={!!deleteDmTarget}
					onClose={() => setDeleteDmTarget(null)}
				/>
			)}
			{selectedProfileUserId && (
				<UserProfileModal
					userId={selectedProfileUserId}
					open={!!selectedProfileUserId}
					onOpenChange={(open) => !open && setSelectedProfileUserId(null)}
				/>
			)}
			<ConversationSearchDialog
				open={showSearchDialog}
				onOpenChange={setShowSearchDialog}
				onCreateNew={openNewChannel}
			/>
		</div>
	);
}
