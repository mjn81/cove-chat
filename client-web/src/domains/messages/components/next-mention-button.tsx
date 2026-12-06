import { AtSign } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { useMentionStore } from '@/store/mentions.store';

interface NextMentionButtonProps {
	channelId: string;
	/** Scrolls the chat to a message (loading older pages until it is there). */
	onJump: (messageId: string) => void;
}

/**
 * Floating "@" button in a chat with unread mentions of you. Each press jumps to the oldest one left and takes it
 * off the list, so the count runs down to nothing and the button goes away.
 */
export const NextMentionButton = ({ channelId, onJump }: NextMentionButtonProps) => {
	const { t } = useTranslation();
	const ids = useMentionStore((s) => s.ids[channelId]);
	const remove = useMentionStore((s) => s.remove);
	if (!ids || ids.length === 0) return null;
	const label = t('chat.next_mention', { count: ids.length });
	return (
		<button
			type="button"
			title={label}
			aria-label={label}
			onClick={() => {
				onJump(ids[0]);
				remove(channelId, ids[0]);
			}}
			className="absolute bottom-4 end-4 z-20 flex h-10 w-10 items-center justify-center rounded-full border border-border bg-popover text-primary shadow-md transition hover:bg-accent active:scale-95"
		>
			<AtSign size={18} />
			<span className="absolute -top-1.5 -end-1.5 flex h-[18px] min-w-[18px] items-center justify-center rounded-full bg-primary px-1 text-[10px] font-bold leading-none tabular-nums text-primary-foreground">
				{ids.length}
			</span>
		</button>
	);
};
