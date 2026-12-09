import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCalendar, IconCheck, IconCopy, IconDownload, IconFlag, IconHash, IconLock, IconShare, IconShield, IconSliders, IconTimer, IconUsers } from '@cove/icons';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { GroupedSection } from '@/components/grouped-list';
import { SegmentedTabs } from '@/components/segmented-tabs';
import { Avatar, ChannelInitialsAvatar } from '@/components/Avatar';
import { ModalShell } from '@/components/modal-shell';
import type { Channel } from '@/types/api';
import { getChannelDisplayName, isDirectMessage } from '@/utils/channel';
import { getFileUrl } from '@/api/client';
import { useAuthStore } from '@/store/auth.slice';
import { useChannelStore } from '@/store/channels.slice';
import { getRoleKey, isAdmin } from '@/utils/role';
import { cn } from '@/lib/utils';
import { currentInviteUrl } from '@/domains/channels/utils/invite-link';
import { FriendPickerModal } from '../FriendPickerModal';
import { ChannelFilesTab } from './files/ChannelFilesTab';
import { formatLocale } from '@/utils/locale';
import { ExportChatDialog } from '@/domains/export/components/export-chat-dialog';
import { ChannelReportsDialog } from '@/domains/reports/components/channel-reports-dialog';

interface ChannelInfoModalProps {
	channel: Channel;
	open: boolean;
	onOpenChange: (open: boolean) => void;
	onOpenSettings?: () => void;
	/** Scrolls the chat to a message (from the Links tab); the dialog closes first. */
	onJumpToMessage?: (messageId: string) => void;
	/** Tab shown first; a direct message opens on its shared files. */
	initialTab?: 'info' | 'files';
}

interface InfoRowProps {
	icon: React.ReactNode;
	label: string;
	children: React.ReactNode;
}

/** One label/value line of the info group. */
const InfoRow: React.FC<InfoRowProps> = ({ icon, label, children }) => (
	<div className="flex items-center justify-between gap-3 py-3 text-sm">
		<div className="flex items-center gap-2.5 text-muted-foreground">
			<span className="shrink-0 text-link">{icon}</span>
			<span className="font-medium">{label}</span>
		</div>
		<div className="font-medium text-foreground">{children}</div>
	</div>
);

/** One tappable line of the actions group. */
const ActionRow: React.FC<{ icon: React.ReactNode; onClick: () => void; testId?: string; children: React.ReactNode }> = ({ icon, onClick, testId, children }) => (
	<button
		type="button"
		onClick={onClick}
		data-testid={testId}
		className="flex w-full items-center gap-3 py-3 text-start text-sm text-foreground transition-colors hover:bg-accent/50"
	>
		<span className="shrink-0 text-link">{icon}</span>
		<span className="min-w-0 flex-1 truncate">{children}</span>
	</button>
);

/**
 * Read-only channel/DM summary (avatar, description, members, created date,
 * invite link). Admins get a shortcut to the settings dialog.
 */
export const ChannelInfoModal: React.FC<ChannelInfoModalProps> = ({
	channel,
	open,
	onOpenChange,
	onOpenSettings,
	onJumpToMessage,
	initialTab = 'info',
}) => {
	const { t } = useTranslation();
	const liveChannel = useChannelStore(
		(state) => state.channels.find((c) => c.id === channel.id) || channel,
	);
	const currentUserId = useAuthStore((state) => state.user?.id);
	const isDM = isDirectMessage(liveChannel);
	const otherMemberId = isDM
		? liveChannel.members?.find((m) => m !== currentUserId)
		: undefined;
	const dmAvatarId = otherMemberId
		? liveChannel.member_avatars?.[otherMemberId]
		: undefined;

	const [copied, setCopied] = useState(false);
	const [showFriendPicker, setShowFriendPicker] = useState(false);
	const [showExport, setShowExport] = useState(false);
	const [showReports, setShowReports] = useState(false);
	const [tab, setTab] = useState<'info' | 'files'>(initialTab);

	const canManage = isAdmin(liveChannel.user_role);

	const handleCopyInvite = () => {
		if (!liveChannel.invite_link) return;
		navigator.clipboard.writeText(currentInviteUrl(liveChannel.invite_link));
		setCopied(true);
		setTimeout(() => setCopied(false), 2000);
	};

	const formattedDate = liveChannel.created_at
		? new Date(liveChannel.created_at).toLocaleDateString(formatLocale(), {
				year: 'numeric',
				month: 'short',
				day: 'numeric',
			})
		: t('channel.info.unknown');

	const memberCount = liveChannel.members?.length ?? 0;
	// A direct message has no name of its own: it shows the other person.
	const displayName = getChannelDisplayName(liveChannel, currentUserId ?? '');
	const compact = tab === 'files';

	const renderAvatar = (size: number) =>
		isDM && otherMemberId ? (
			<Avatar userId={otherMemberId} avatarId={dmAvatarId} size={size} />
		) : liveChannel.avatar_id ? (
			<img
				src={getFileUrl(liveChannel.avatar_id)}
				alt={liveChannel.name}
				className="h-full w-full object-cover"
				draggable={false}
				onError={(e) => {
					(e.target as HTMLElement).style.display = 'none';
				}}
			/>
		) : (
			<ChannelInitialsAvatar id={liveChannel.id} name={displayName} size={size} />
		);

	return (
		<ModalShell
			open={open}
			onOpenChange={onOpenChange}
			title={t('channel.info.title', { name: getChannelDisplayName(liveChannel, currentUserId ?? '') })}
			size="lg"
			chromeless
		>
			{compact ? (
				// The Files tab needs the height for its list: a one-line header replaces the banner and big avatar.
				<div className="flex items-center gap-3 px-5 pb-1 pe-14 pt-4 sm:px-8" data-testid="channel-info-compact-header">
					<div className="flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-full border border-border bg-card">
						{renderAvatar(40)}
					</div>
					<h2 className="min-w-0 flex-1 truncate text-lg font-bold leading-tight text-foreground">
						{displayName}
					</h2>
				</div>
			) : (
				/* Banner: flat theme colour, no gradients */
				<div className="h-28 w-full bg-primary sm:h-32" />
			)}

			<div className={cn('flex min-w-0 flex-col gap-5 px-5 pb-6 sm:px-8 sm:pb-8', compact && 'gap-3 pt-3')}>
				{/* Avatar & channel type badge */}
				{!compact && <div className="relative z-20 -mt-14 flex items-end justify-between gap-3 sm:-mt-16">
					<div className="flex h-24 w-24 shrink-0 items-center justify-center overflow-hidden rounded-full border-4 border-card bg-card sm:h-28 sm:w-28">
						{renderAvatar(112)}
					</div>

					{!isDM && <Badge
						variant="outline"
						className={cn(
							'mb-2 shrink-0 gap-1.5 px-3 py-1.5',
							liveChannel.is_private
								? 'border-warning/40 bg-warning/15 text-warning'
								: 'border-success/40 bg-success/15 text-success',
						)}
					>
						{liveChannel.is_private ? (
							<>
								<IconLock size={13} className="shrink-0" />
								<span>{t('channel.info.private')}</span>
							</>
						) : (
							<>
								<IconHash size={13} className="shrink-0" />
								<span>{t('channel.info.public')}</span>
							</>
						)}
					</Badge>}
				</div>}

				{/* Name & description */}
				{!compact && <div className="flex min-w-0 flex-col gap-1.5">
					<h2 className="truncate text-xl font-bold leading-tight text-foreground sm:text-2xl">
						{displayName}
					</h2>
					{liveChannel.description ? (
						<p dir="auto" className="align-ui-start whitespace-pre-wrap break-words text-sm leading-relaxed text-muted-foreground">
							{liveChannel.description}
						</p>
					) : (
						<p className="text-sm italic text-muted-foreground">
							{t('channel.info.no_description')}
						</p>
					)}
				</div>}

				<SegmentedTabs
					value={tab}
					onChange={setTab}
					label={t('channel.info.title', { name: displayName })}
					options={(['info', 'files'] as const).map((id) => ({ id, label: t(`channel.info.tab_${id}`) }))}
				/>

				{tab === 'files' && (
					<ChannelFilesTab
						channelId={liveChannel.id}
						memberNames={liveChannel.member_names}
						onJumpToMessage={
							onJumpToMessage &&
							((id) => {
								onOpenChange(false);
								onJumpToMessage(id);
							})
						}
					/>
				)}

				{/* Meta card */}
				<GroupedSection tone="background" className={cn(tab !== 'info' && 'hidden')}>
					<InfoRow icon={<IconUsers size={16} />} label={t('channel.info.members')}>
						{memberCount}
					</InfoRow>


					<InfoRow icon={<IconCalendar size={16} />} label={t('channel.info.created')}>
						<bdi dir="ltr">{formattedDate}</bdi>
					</InfoRow>

					{(liveChannel.effective_retention_days ?? 0) > 0 && (
						<>
							<InfoRow icon={<IconTimer size={16} />} label={t('channel.info.retention_label')}>
								{t('channel.info.retention', { days: liveChannel.effective_retention_days })}
							</InfoRow>
						</>
					)}

					{liveChannel.user_role && (
						<>
							<InfoRow icon={<IconShield size={16} />} label={t('channel.info.your_role')}>
								<Badge variant="secondary" className="uppercase tracking-wider">
									{t(getRoleKey(liveChannel.user_role))}
								</Badge>
							</InfoRow>
						</>
					)}

						{liveChannel.invite_link && (
							<>
								<div className="flex w-full min-w-0 flex-col gap-2 py-3">
									<div className="flex items-center justify-between text-xs font-medium text-muted-foreground">
										<span className="flex items-center gap-1.5">
											<IconShare size={13} className="text-link" />
											<span>{t('channel.info.invite_title')}</span>
										</span>
										<span className="text-[11px]">{t('channel.info.share_hint')}</span>
									</div>
									<div className="flex w-full min-w-0 items-center gap-2">
										<Button
											type="button"
											size="sm"
											onClick={() => setShowFriendPicker(true)}
											className="h-8 flex-1 gap-1.5 text-xs"
										>
											<IconShare size={13} />
											<span>{t('channel.info.share')}</span>
										</Button>
										<Button
											type="button"
											size="sm"
											variant="secondary"
											onClick={handleCopyInvite}
											className="h-8 flex-1 gap-1.5 text-xs"
										>
											{copied ? (
												<>
													<IconCheck size={13} />
													<span>{t('channel.info.copied')}</span>
												</>
											) : (
												<>
													<IconCopy size={13} />
													<span>{t('channel.info.copy_invite')}</span>
												</>
											)}
										</Button>
									</div>
								</div>
							</>
						)}
				</GroupedSection>

				{/* Export: every member may keep a copy of what they can read. Reports: owners and admins of a group channel
				    (the server decides). Settings: admins. One grouped list, one level of rounding. */}
				{tab === 'info' && (
					<GroupedSection tone="background">
						<ActionRow icon={<IconDownload size={18} />} onClick={() => setShowExport(true)} testId="export-chat-item">
							{t('export.menu_item')}
						</ActionRow>
						{canManage && !isDM && (
							<ActionRow icon={<IconFlag size={18} />} onClick={() => setShowReports(true)} testId="channel-reports-item">
								{t('reports.queue.title')}
							</ActionRow>
						)}
						{canManage && onOpenSettings && (
							<ActionRow
								icon={<IconSliders size={18} />}
								onClick={() => {
									onOpenChange(false);
									onOpenSettings();
								}}
							>
								{t('channel.info.settings')}
							</ActionRow>
						)}
					</GroupedSection>
				)}
			</div>
			{showReports && <ChannelReportsDialog channelId={liveChannel.id} onOpenChange={setShowReports} onJumped={() => onOpenChange(false)} />}
			{showExport && <ExportChatDialog channel={liveChannel} open onOpenChange={setShowExport} />}
			{showFriendPicker && (
				<FriendPickerModal
					open
					onOpenChange={setShowFriendPicker}
					channelName={liveChannel.name}
					channelAvatarId={liveChannel.avatar_id}
					inviteLink={liveChannel.invite_link}
				/>
			)}
		</ModalShell>
	);
};
