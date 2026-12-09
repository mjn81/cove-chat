import React from 'react';
import { useTranslation } from 'react-i18next';
import { IconGlobe, IconLoader, IconLock, IconUsers } from '@cove/icons';

import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { useBubble } from '@/domains/messages/components/bubble-context';
import { ChannelAvatar } from '@/components/Avatar';
import { useGetInvitePreview, useJoinInvite } from '@/domains/channels/hooks/use-invite';
import { useChannelStore } from '@/store/store';
import type { Channel } from '@/types/api';

/**
 * The invite card's frame inside a message bubble: a lightly tinted surface with an accent bar on the leading edge,
 * like the link preview card. The tint is made from the bubble's own text colour, so it works on own (blue) and
 * incoming bubbles, in light and dark themes.
 */
const BubbleShell = ({ own, children }: { own: boolean; children: React.ReactNode }) => (
	<div
		data-bubble-chrome-ok
		data-testid="invite-card"
		className={`mt-1.5 flex w-72 max-w-full min-w-0 flex-col gap-2.5 rounded-lg border-s-[3px] py-2.5 pe-3 ps-3 text-start ${
			own ? 'border-message-own-foreground/60 bg-message-own-foreground/[0.10]' : 'border-primary bg-foreground/[0.05]'
		}`}
	>
		{children}
	</div>
);

interface JoinPreviewProps {
	inviteCode: string;
	/** Called after joining or opening, with the channel that is now in the user's list (if found). */
	onDone?: (channel: Channel | undefined) => void;
}

/**
 * Invite card: shows the channel behind an invite code (name, avatar, member count) and lets the
 * user join, or open it when they already belong. Backend error messages are shown as-is.
 *
 * @param inviteCode - The code from a `/join/<code>` link.
 * @param onDone - Notified once the user has joined or chosen to open the channel.
 */
export const JoinPreview: React.FC<JoinPreviewProps> = ({ inviteCode, onDone }) => {
	const { t } = useTranslation();
	const bubble = useBubble();
	/** Frames the card: the tinted bubble form inside a message, a plain Card elsewhere. */
	const frame = (className: string, children: React.ReactNode) =>
		bubble ? <BubbleShell own={bubble.own}>{children}</BubbleShell> : <Card className={className}>{children}</Card>;
	const refreshChannels = useChannelStore((state) => state.refreshChannels);
	const setActiveChannel = useChannelStore((state) => state.setActiveChannel);
	const preview = useGetInvitePreview(inviteCode);
	const join = useJoinInvite();

	const openChannel = async (id: string) => {
		await refreshChannels();
		const channel = useChannelStore.getState().channels.find((c) => c.id === id);
		if (channel) setActiveChannel(channel);
		onDone?.(channel);
	};

	const handleJoin = async () => {
		try {
			const joined = await join.mutateAsync(inviteCode);
			await openChannel(joined.id);
		} catch {
			// Surfaced below through join.error.
		}
	};

	if (preview.isLoading) {
		return frame(
			'mt-2 flex max-w-sm items-center justify-center bg-background p-4',
			<div className="flex items-center justify-center py-2">
				<IconLoader size={18} className="animate-spin text-muted-foreground" />
			</div>,
		);
	}

	if (preview.isError || !preview.data) {
		return frame(
			'mt-2 max-w-sm border-destructive/40 bg-background p-4',
			<span className="text-xs font-medium text-destructive">
				{preview.error?.message || t('channel.invite.preview.load_failed')}
			</span>,
		);
	}

	const data = preview.data;
	/** On an own (blue) bubble the button is a translucent wash of the bubble's text colour, not a dark slab. */
	const actionTone = bubble?.own
		? 'border-0 bg-message-own-foreground/[0.18] text-message-own-foreground shadow-none hover:bg-message-own-foreground/[0.28]'
		: '';
	return frame(
		'mt-2 flex max-w-sm flex-col gap-3 border-primary/20 bg-background p-4',
		<>
			<div className="flex items-center gap-3">
				<ChannelAvatar id={data.id} name={data.name} avatarId={data.avatar_id} size={40} />
				<div className="flex min-w-0 flex-1 flex-col">
					<span dir="auto" className="align-ui-start truncate text-sm font-bold text-foreground">{data.name}</span>
					<span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground">
						<span className="flex items-center gap-1">
							<IconUsers size={12} />
							{t('channel.invite.preview.members', { count: data.member_count })}
						</span>
						<span className="flex items-center gap-1">
							{data.is_private ? <IconLock size={12} /> : <IconGlobe size={12} />}
							{data.is_private ? t('channel.invite.preview.private') : t('channel.invite.preview.public')}
						</span>
					</span>
				</div>
			</div>

			{data.description && (
				<p dir="auto" className="align-ui-start line-clamp-2 break-words text-xs text-muted-foreground">{data.description}</p>
			)}

			{join.error && (
				<span className="px-1 text-[11px] font-medium text-destructive">
					{join.error.message || t('channel.invite.preview.join_failed')}
				</span>
			)}

			{data.already_member ? (
				<Button size="sm" variant="secondary" className={`w-full font-bold ${actionTone}`} onClick={() => openChannel(data.id)}>
					{t('channel.invite.preview.open')}
				</Button>
			) : (
				<Button size="sm" className={`w-full gap-2 font-bold ${actionTone}`} onClick={handleJoin} disabled={join.isPending}>
					{join.isPending ? t('channel.invite.preview.joining') : t('channel.invite.preview.join')}
				</Button>
			)}
		</>,
	);
};

