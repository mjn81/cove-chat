import React, { useState, useMemo } from 'react';
import { IconCheckCircle, IconCircle, IconLoader, IconSearch, IconSend } from '@cove/icons';
import { useChannelStore, useAuthStore } from '@/store/store';
import { Avatar, SavedAvatar } from '../Avatar';
import { type Message } from '@/types/api';
import { wsSendMessage, getChannelKey } from '@/ws';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { EmptyState } from '@/components/empty-state';
import { ListRow } from '@/components/list-row';
import { ModalShell } from '@/components/modal-shell';
import { logger } from '@/utils/logger';
import { getChannelDisplayName } from '@/store/store';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { encryptAndUploadFile } from '@/domains/files/utils/upload-encrypted-file';
import { copyMessageToChannels } from '@/domains/messages/utils/forward-copy';
import { foldForSearch } from '@/utils/search';

interface ForwardModalProps {
	/** Messages to forward, oldest first. Omit when sharing a file instead. */
	messages?: (Message & { text?: string })[];
	/** A file to send as a new message to every picked chat (the chat picker is reused; no message is forwarded). */
	outgoingFile?: File;
	/** Already-translated dialog title; defaults to the forward title. */
	title?: string;
	onClose: () => void;
}

export const ForwardModal: React.FC<ForwardModalProps> = ({ messages = [], outgoingFile, title, onClose }) => {
	const { t } = useTranslation();
	const { channels } = useChannelStore();
	const { user } = useAuthStore();
	const [selectedIds, setSelectedIds] = useState<string[]>([]);
	const [search, setSearch] = useState('');
	const [sending, setSending] = useState(false);

	const filteredChannels = useMemo(() => {
		return channels
			.filter((c) => {
				const displayName = getChannelDisplayName(c, user?.id || '');
				return foldForSearch(displayName).includes(foldForSearch(search));
			})
			.sort((a, b) => {
				const nameA = getChannelDisplayName(a, user?.id || '');
				const nameB = getChannelDisplayName(b, user?.id || '');
				return nameA.localeCompare(nameB);
			});
	}, [channels, search, user?.id]);

	const handleToggle = (id: string) => {
		setSelectedIds((prev) =>
			prev.includes(id) ? prev.filter((i) => i !== id) : [...prev, id],
		);
	};

	/** Re-sends one message to every picked chat (files and voice notes are re-encrypted for each). */
	const forwardOne = (message: Message & { text?: string }) => copyMessageToChannels(message, selectedIds);

	/** Sends a plain file (a theme export, say) as an ordinary file message, encrypted per chat like any upload. */
	const sendOutgoingFile = async (file: File) => {
		for (const targetId of selectedIds) {
			const targetKey = getChannelKey(targetId);
			if (!targetKey) throw new Error(`No key for channel ${targetId}`);
			const uploaded = await encryptAndUploadFile({ file, channelKey: targetKey, channelId: targetId, asDocument: true });
			await wsSendMessage(targetId, uploaded.metadata(), 'file', 'zstd');
		}
	};

	const handleForward = async () => {
		if (selectedIds.length === 0 || sending) return;
		setSending(true);
		try {
			if (outgoingFile) await sendOutgoingFile(outgoingFile);
			// In reading order, so the copies arrive in the order they were written.
			for (const message of messages) await forwardOne(message);
			if (outgoingFile) toast.success(t('themes.editor.shared', { count: selectedIds.length }));
			onClose();
		} catch (err) {
			logger.error('Forwarding failed', { error: String(err) });
			toast.error(t('chat.forward.failed'));
		} finally {
			setSending(false);
		}
	};

	return (
		<ModalShell
			open
			onOpenChange={onClose}
			title={title ?? t('chat.forward.title')}
			bodyClassName="p-0"
			footer={
				<div className="flex w-full items-center justify-between gap-2">
					<span className="text-sm font-medium text-muted-foreground">
						{t('chat.forward.selected', { count: selectedIds.length })}
					</span>
					<div className="flex gap-2">
						<Button type="button" variant="ghost" onClick={onClose}>
							{t('common.cancel')}
						</Button>
						<Button
							type="button"
							disabled={selectedIds.length === 0 || sending}
							onClick={handleForward}
						>
							{sending ? (
								<>
									<IconLoader size={16} className="animate-spin" />
									{t('chat.forward.sending')}
								</>
							) : (
								<>
									<IconSend size={16} className="rtl:-scale-x-100" />
									{t('chat.forward.forward')}
								</>
							)}
						</Button>
					</div>
				</div>
			}
		>
			<div className="border-b border-border bg-muted px-6 py-3">
				<div className="relative">
					<IconSearch
						className="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-muted-foreground"
						size={18}
					/>
					<Input
						autoFocus
						className="ps-10"
						placeholder={t('chat.forward.search_placeholder')}
						aria-label={t('chat.forward.search_placeholder')}
						autoComplete="off"
						autoCapitalize="off"
						autoCorrect="off"
						spellCheck={false}
						value={search}
						onChange={(e) => setSearch(e.target.value)}
					/>
				</div>
			</div>

			<div className="max-h-[300px] space-y-1 overflow-y-auto px-3 py-1">
				{filteredChannels.map((channel) => {
					const isSelected = selectedIds.includes(channel.id);
					const isDM = isDirectMessage(channel);
					const otherId = isDM
						? channel.members.find((m) => m !== user?.id) || channel.id
						: channel.id;

					return (
						<ListRow
							key={channel.id}
							selected={isSelected}
							className="rounded-lg px-3 py-2"
							onClick={() => handleToggle(channel.id)}
							leading={
								isSavedChannel(channel) ? (
									<SavedAvatar size={40} />
								) : (
									<Avatar
										userId={otherId}
										avatarId={isDM ? channel.member_avatars?.[otherId] : undefined}
										size={40}
									/>
								)
							}
							title={getChannelDisplayName(channel, user?.id || '')}
							subtitle={
								isSavedChannel(channel)
									? undefined
									: isDM
										? t('chat.forward.direct_message')
										: t('chat.forward.members', { count: channel.members.length })
							}
							trailing={
								isSelected ? (
									<IconCheckCircle size={20} className="text-link" />
								) : (
									<IconCircle size={20} className="text-muted-foreground opacity-40" />
								)
							}
						/>
					);
				})}
				{filteredChannels.length === 0 && (
					<EmptyState title={t('chat.forward.no_results')} />
				)}
			</div>
		</ModalShell>
	);
};
