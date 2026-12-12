import React from 'react';
import { useTranslation } from 'react-i18next';
import { IconBot, IconCompass, IconGlobe, IconHash, IconLoader, IconPlus, IconUser } from '@cove-suite/icons';

import { Avatar, ChannelAvatar, IconAvatar, SavedAvatar } from '@/components/Avatar';
import { isSavedChannel } from '@/utils/channel';
import { Button, EmptyState, SearchField } from '@cove-suite/ui';
import { ScrollArea } from '@/components/ui/scroll-area';
import { NoSearchResultsDoodle } from '@/components/doodles';
import { RemoteBadge } from '@/domains/federation/components/remote-badge';
import { formatFederatedAddress } from '@/domains/federation/utils/federation';
import { ModalShell } from '@/components/modal-shell';
import { StatusDot } from '@/domains/users/components/status-dot';
import { normalizeStatus } from '@/domains/users/utils/status';
import { useAuthStore, getChannelDisplayName } from '@/store/store';
import { isMac } from '@/utils/wails';
import { cn } from '@/lib/utils';
import type { Channel } from '@/types/api';
import { useConversationSearch } from '../hooks/use-conversation-search';
import type { SearchFilter } from '../utils/conversation-search';
import { HashMark, KeyCap, SearchRow, SearchSectionTitle, UnreadBadge } from './search-rows';
import { BotBadge } from '@/domains/bots/components/bot-badge';
import { BotsExplore } from '@/domains/bots/components/bots-explore';
import { useBotsSupported } from '@/domains/bots/hooks/use-bots';
import { JoinPreview } from '@/components/Chat/JoinPreview';
import { inviteCodeFromText } from '../utils/invite-message';

interface ConversationSearchDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** Offers a "New channel" button when nothing matches (DMs are started from the results). */
	onCreateNew?: () => void;
	/** Opens an account's profile (a bot found by name opens its profile instead of a chat). */
	onOpenProfile?: (userId: string) => void;
}

/**
 * Command-palette style search over the user's conversations and public
 * channels (Ctrl/Cmd+K), with arrow-key navigation.
 */
export const ConversationSearchDialog: React.FC<ConversationSearchDialogProps> = ({
	open,
	onOpenChange,
	onCreateNew,
	onOpenProfile,
}) => {
	const { t } = useTranslation();

	return (
		<ModalShell
			open={open}
			onOpenChange={onOpenChange}
			title={t('search.title')}
			size="lg"
			chromeless
			hideClose
			className="top-[36%] sm:top-[40%]"
			bodyClassName="max-h-none overflow-visible"
		>
			{/* Mounted only while open, so query and selection reset on every open. */}
			<SearchPanel onClose={() => onOpenChange(false)} onCreateNew={onCreateNew} onOpenProfile={onOpenProfile} />
		</ModalShell>
	);
};

const FILTERS: { id: SearchFilter; labelKey: string; icon?: React.ElementType }[] = [
	{ id: 'all', labelKey: 'search.filter_all' },
	{ id: 'dms', labelKey: 'search.filter_dms', icon: IconUser },
	{ id: 'channels', labelKey: 'search.filter_channels', icon: IconHash },
	{ id: 'explore', labelKey: 'search.filter_explore', icon: IconCompass },
	{ id: 'bots', labelKey: 'search.filter_bots', icon: IconBot },
];

const SearchPanel = ({
	onClose,
	onCreateNew,
	onOpenProfile,
}: {
	onClose: () => void;
	onCreateNew?: () => void;
	onOpenProfile?: (userId: string) => void;
}) => {
	const { t } = useTranslation();
	const user = useAuthStore((s) => s.user);
	const relationships = useAuthStore((s) => s.relationships);
	const s = useConversationSearch(onClose, onOpenProfile);
	const { dms, groupChannels, publicChannels, people, address, items } = s.sections;

	// Position of each row in the flattened list, so keyboard selection matches what is on screen.
	const indexOf = (type: 'channel' | 'explore', id: string) =>
		items.findIndex((it) => it.type === type && it.channel.id === id);
	const indexOfUser = (id: string) => items.findIndex((it) => it.type === 'user' && it.user.id === id);
	const addressIndex = items.findIndex((it) => it.type === 'address');

	const counts: Record<SearchFilter, number | null> = { ...s.counts, explore: null, bots: null };
	const botsSupported = useBotsSupported();

	const newEntry = () => {
		onClose();
		onCreateNew?.();
	};

	const shortcut = isMac() ? '⌘K' : 'Ctrl+K';
	// A pasted invite link is opened as the join card (same as following it in a browser).
	const pastedInvite = inviteCodeFromText(s.search);

	return (
		<div onKeyDown={s.handleKeyDown}>
			<div className="border-b border-border/60 p-2.5">
				<SearchField
					autoFocus
					value={s.search}
					onValueChange={s.setSearch}
					placeholder={t('search.placeholder')}
					aria-label={t('search.placeholder')}
					clearLabel={t('friends.clear')}
				/>
			</div>

			<div className="flex items-center gap-1.5 border-b border-border/40 bg-secondary/15 px-4 py-2 text-xs" role="tablist">
				{FILTERS.filter((f) => f.id !== 'bots' || botsSupported).map(({ id, labelKey, icon: Icon }) => (
					<button
						key={id}
						type="button"
						role="tab"
						aria-selected={s.filter === id}
						onClick={() => s.setFilter(id)}
						className={cn(
							'flex cursor-pointer items-center gap-1.5 rounded-lg px-3 py-1 font-medium transition',
							s.filter === id
								? 'bg-primary text-primary-foreground'
								: 'text-muted-foreground hover:bg-accent/50 hover:text-foreground',
						)}
					>
						{Icon && <Icon className="h-3.5 w-3.5" />}
						<span>{t(labelKey)}</span>
						{counts[id] !== null && <span className="text-[10px] opacity-75">{counts[id]}</span>}
					</button>
				))}
			</div>

			<ScrollArea className="max-h-[380px] overflow-y-auto px-2 py-2 sm:max-h-[420px]">
				{pastedInvite ? (
					<div className="flex justify-center p-2" data-testid="pasted-invite">
						<JoinPreview key={pastedInvite} inviteCode={pastedInvite} onDone={onClose} />
					</div>
				) : s.filter === 'bots' ? (
					<BotsExplore
						bots={s.botItems}
						isFetching={s.isFetchingBots}
						selectedIndex={s.selectedIndex}
						onHover={s.setSelectedIndex}
						onOpenProfile={onOpenProfile ? s.openBotProfile : undefined}
						onOpened={s.onBotOpened}
					/>
				) : items.length === 0 ? (
					<EmptyState
						illustration={NoSearchResultsDoodle}
						surface="popover"
						title={t('search.empty_title')}
						description={s.search ? t('search.empty_hint') : t('search.empty_category')}
						action={
							onCreateNew && (
								<div className="flex items-center gap-2">
									<Button type="button" size="sm" onClick={newEntry} className="gap-1.5">
										<IconPlus className="h-3.5 w-3.5" />
										{t('search.new_channel')}
									</Button>
								</div>
							)
						}
					/>
				) : (
					<div className="flex flex-col gap-1 pb-2">
						{(s.filter === 'all' || s.filter === 'dms') && dms.length > 0 && (
							<Section title={t('search.section_dms')}>
								{dms.map((ch) => {
									const index = indexOf('channel', ch.id);
									const otherId = ch.members.find((m) => m !== user?.id) || ch.members[0] || ch.id;
									const status = ch.member_statuses?.[otherId] || 'offline';
									const blocked = relationships.some((r) => r.to_user_id === otherId && r.type === 'blocked');
									return (
										<SearchRow
											key={ch.id}
											selected={s.selectedIndex === index}
											onClick={() => s.openChannel(ch)}
											onHover={() => s.setSelectedIndex(index)}
											leading={
												<>
													<Avatar userId={otherId} avatarId={ch.member_avatars?.[otherId]} size={36} />
													<StatusDot
														status={status}
														className="absolute -bottom-0.5 -end-0.5 h-2.5 w-2.5 border-2 border-background"
													/>
												</>
											}
											title={
												<>
													{getChannelDisplayName(ch, user?.id ?? '')}
													{ch.federated_domain && <RemoteBadge domain={ch.federated_domain} className="ms-1.5" />}
													{blocked && (
														<span className="ms-1.5 rounded bg-destructive/10 px-1 text-[10px] text-destructive">
															{t('sidebar.blocked')}
														</span>
													)}
												</>
											}
											subtitle={t(`status.${normalizeStatus(status)}`)}
											trailing={(ch.unread_count ?? 0) > 0 && <UnreadBadge count={ch.unread_count ?? 0} />}
										/>
									);
								})}
							</Section>
						)}

						{people.length > 0 && (
							<Section
								title={t('search.section_people')}
								aside={s.isSearchingUsers && <IconLoader className="h-3 w-3 animate-spin text-link" />}
							>
								{people.map((u) => {
									const index = indexOfUser(u.id);
									return (
										<SearchRow
											key={u.id}
											selected={s.selectedIndex === index}
											onClick={() => s.startDm(u)}
											onHover={() => s.setSelectedIndex(index)}
											leading={<Avatar userId={u.id} avatarId={u.avatar_id} size={36} />}
											title={
												<>
													{u.username}
													{u.is_bot && <BotBadge verified={u.verified} parent={u.parent_username} className="ms-1.5 self-center" />}
												</>
											}
											subtitle={t(`status.${normalizeStatus(u.status)}`)}
											trailing={
												s.startingDmId === u.id ? (
													<IconLoader className="h-4 w-4 animate-spin text-link" />
												) : (
													<span className="text-xs text-muted-foreground">{u.is_bot ? t('profile.title') : t('search.message_user')}</span>
												)
											}
										/>
									);
								})}
							</Section>
						)}

						{address && (
							<Section title={t('federation.search.section')}>
								<SearchRow
									selected={s.selectedIndex === addressIndex}
									onClick={() => s.messageAddress(address)}
									onHover={() => s.setSelectedIndex(addressIndex)}
									leading={<IconAvatar icon={IconGlobe} size={36} className="bg-muted text-muted-foreground" />}
									title={<span dir="ltr">{formatFederatedAddress(address.name, address.domain)}</span>}
									subtitle={t('federation.search.hint', { domain: address.domain })}
									trailing={
										s.lookingUp ? (
											<IconLoader className="h-4 w-4 animate-spin text-link" />
										) : (
											<span className="text-xs text-muted-foreground">{t('search.message_user')}</span>
										)
									}
								/>
							</Section>
						)}

						{(s.filter === 'all' || s.filter === 'channels') && groupChannels.length > 0 && (
							<Section title={t('search.section_channels')}>
								{groupChannels.map((ch: Channel) => {
									const index = indexOf('channel', ch.id);
									return (
										<SearchRow
											key={ch.id}
											selected={s.selectedIndex === index}
											onClick={() => s.openChannel(ch)}
											onHover={() => s.setSelectedIndex(index)}
											leading={
												isSavedChannel(ch) ? (
													<SavedAvatar size={36} />
												) : (
													<ChannelAvatar id={ch.id} name={ch.name} avatarId={ch.avatar_id} size={36} />
												)
											}
											titleIcon={
												isSavedChannel(ch) ? undefined : <HashMark />
											}
											title={isSavedChannel(ch) ? t('savedMessages.title') : ch.name}
											subtitle={
												isSavedChannel(ch)
													? undefined
													: ch.description || t('sidebar.members_count', { count: ch.members?.length ?? 0 })
											}
											trailing={(ch.unread_count ?? 0) > 0 && <UnreadBadge count={ch.unread_count ?? 0} />}
										/>
									);
								})}
							</Section>
						)}

						{(s.filter === 'all' || s.filter === 'explore') && (publicChannels.length > 0 || s.isExploring) && (
							<Section
								title={t('search.section_public')}
								aside={s.isExploring && <IconLoader className="h-3 w-3 animate-spin text-link" />}
							>
								{publicChannels.map((ch) => {
									const index = indexOf('explore', ch.id);
									return (
										<SearchRow
											key={ch.id}
											selected={s.selectedIndex === index}
											onClick={() => s.joinChannel(ch)}
											onHover={() => s.setSelectedIndex(index)}
											leading={<ChannelAvatar id={ch.id} name={ch.name} avatarId={ch.avatar_id} size={36} />}
											titleIcon={<IconCompass className="me-1.5 h-3.5 w-3.5 shrink-0 self-center text-link" />}
											title={ch.name}
											subtitle={ch.description || t('sidebar.members_count', { count: ch.member_count ?? 0 })}
											trailing={
												<Button
													type="button"
													size="sm"
													disabled={s.joiningId === ch.id}
													onClick={(e) => {
														e.stopPropagation();
														s.joinChannel(ch);
													}}
													className="h-7 px-2.5 text-xs"
												>
													{s.joiningId === ch.id ? (
														<IconLoader className="h-3 w-3 animate-spin" />
													) : (
														t('sidebar.join')
													)}
												</Button>
											}
										/>
									);
								})}
							</Section>
						)}
					</div>
				)}
			</ScrollArea>

			<div className="flex items-center justify-between border-t border-border/40 bg-secondary/30 px-4 py-2 text-[11px] text-muted-foreground">
				<div className="flex items-center gap-3">
					<span className="flex items-center gap-1">
						<KeyCap>↑</KeyCap>
						<KeyCap>↓</KeyCap>
						<span>{t('search.hint_navigate')}</span>
					</span>
					<span className="flex items-center gap-1">
						<KeyCap>↵</KeyCap>
						<span>{t('search.hint_select')}</span>
					</span>
					<span className="flex items-center gap-1">
						<KeyCap>esc</KeyCap>
						<span>{t('search.hint_close')}</span>
					</span>
				</div>
				<div className="hidden items-center gap-1.5 font-mono text-[10px] text-muted-foreground/80 sm:flex">
					<span>{t('search.shortcut')}</span>
					<KeyCap>{shortcut}</KeyCap>
				</div>
			</div>
		</div>
	);
};

const Section = ({
	title,
	aside,
	children,
}: {
	title: string;
	aside?: React.ReactNode;
	children: React.ReactNode;
}) => (
	<div className="mb-2">
		<SearchSectionTitle>
			<span>{title}</span>
			{aside}
		</SearchSectionTitle>
		<div className="flex flex-col gap-0.5">{children}</div>
	</div>
);
