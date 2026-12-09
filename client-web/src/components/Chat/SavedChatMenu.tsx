import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { IconEraser, IconMoreVertical } from '@cove/icons';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { ConfirmModal } from '@/components/ConfirmModal';
import { IconButton } from '@/components/icon-button';
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { apiClearHistory } from '@/api/client';
import { pinsKey } from '@/domains/pins/hooks/use-pins';
import { useChannelStore } from '@/store/store';
import type { Channel } from '@/types/api';

/**
 * The "more" menu of the Saved Messages chat header. Its one action clears the history for this account (the server
 * hides everything older than now), after a confirmation.
 */
export function SavedChatMenu({ channel }: { channel: Channel }) {
	const { t } = useTranslation();
	const qc = useQueryClient();
	const setLastMessagePreview = useChannelStore((s) => s.setLastMessagePreview);
	const refreshChannels = useChannelStore((s) => s.refreshChannels);
	const [confirming, setConfirming] = useState(false);

	const run = async () => {
		try {
			await apiClearHistory(channel.id);
			// Drops the loaded pages and reloads the (now empty) first page of the open chat.
			await qc.resetQueries({ queryKey: ['messages', channel.id], exact: true });
			// Pins of the cleared messages are hidden for this account now.
			void qc.invalidateQueries({ queryKey: pinsKey(channel.id) });
			setLastMessagePreview(channel.id, undefined);
			void refreshChannels();
			toast.success(t('savedMessages.cleared'));
		} catch {
			toast.error(t('savedMessages.clearFailed'));
		}
	};

	return (
		<>
			<DropdownMenu>
				<DropdownMenuTrigger asChild>
					<IconButton label={t('savedMessages.moreActions')}>
						<IconMoreVertical size={20} />
					</IconButton>
				</DropdownMenuTrigger>
				<DropdownMenuContent align="end" className="w-52">
					<DropdownMenuItem className="cursor-pointer gap-2" onSelect={() => setConfirming(true)}>
						<IconEraser size={16} />
						{t('savedMessages.clearHistory')}
					</DropdownMenuItem>
				</DropdownMenuContent>
			</DropdownMenu>
			<ConfirmModal
				isOpen={confirming}
				onClose={() => setConfirming(false)}
				onConfirm={() => void run()}
				title={t('savedMessages.clearTitle')}
				message={t('savedMessages.clearMessage')}
				confirmText={t('savedMessages.clearConfirm')}
				variant="danger"
			/>
		</>
	);
}
