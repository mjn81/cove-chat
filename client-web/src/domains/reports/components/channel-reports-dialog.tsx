import { useTranslation } from 'react-i18next';

import { ModalShell } from '@/components/modal-shell';
import { ReportsQueue } from './reports-queue';

interface ChannelReportsDialogProps {
	channelId: string;
	onOpenChange: (open: boolean) => void;
	/** Called after a moderator jumped to a reported message, so the screens in front of the chat can close too. */
	onJumped?: () => void;
}

/** The reports filed in a channel, for its owner and admins (opened from the channel info). */
export function ChannelReportsDialog({ channelId, onOpenChange, onJumped }: ChannelReportsDialogProps) {
	const { t } = useTranslation();
	return (
		<ModalShell open onOpenChange={onOpenChange} title={t('reports.queue.title')} description={t('reports.queue.hint_channel')} size="lg">
			<ReportsQueue channelId={channelId} onJumped={() => {
					onOpenChange(false);
					onJumped?.();
				}} />
		</ModalShell>
	);
}
