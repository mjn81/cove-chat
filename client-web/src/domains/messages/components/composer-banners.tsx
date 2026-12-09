import { useTranslation } from 'react-i18next';
import { IconAlertCircle, IconClose, IconReply } from '@cove/icons';

import { IconButton } from '@/components/icon-button';
import type { Message } from '@/types/api';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { stripMarkdown } from '@/lib/markdown';

/** Dismissible red strip above the composer for send failures. */
export const SendErrorBanner = ({ message, onDismiss }: { message: string; onDismiss: () => void }) => {
	const { t } = useTranslation();
	return (
		<div
			role="alert"
			className="mb-1.5 flex items-center justify-between gap-2 rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-1.5 text-[12px] font-medium text-destructive animate-in slide-in-from-bottom-2 duration-150"
		>
			<div className="flex min-w-0 items-center gap-1.5">
				<IconAlertCircle size={13} className="shrink-0" />
				<span className="truncate">{message}</span>
			</div>
			<IconButton label={t('composer.dismiss')} onClick={onDismiss} className="h-5 w-5 rounded-full">
				<IconClose size={12} />
			</IconButton>
		</div>
	);
};

interface ReplyPreviewProps {
	/** Message being replied to (decrypted text when available). */
	message: Message & { text?: string };
	/** Display name of the sender. */
	senderName: string;
	onCancel?: () => void;
}

/** "Replying to ..." strip attached to the top of the composer. */
export const ReplyPreview = ({ message, senderName, onCancel }: ReplyPreviewProps) => {
	const { t } = useTranslation();
	return (
		<div className="mb-2 flex items-center justify-between gap-3 rounded-xl bg-background/60 px-3 py-1.5 animate-in slide-in-from-bottom-2 duration-150">
			<div className="flex min-w-0 items-center gap-2">
				<IconReply size={14} className="shrink-0 text-muted-foreground rtl:-scale-x-100" />
				<span className="text-[13px] text-muted-foreground">
					{t('composer.replying_to')} <span className="font-bold text-foreground">{senderName}</span>
				</span>
				<span className="truncate border-s border-border ps-2 text-[13px] italic text-muted-foreground/70">
					{message.text ? <EmojiText text={stripMarkdown(message.text)} em={1.25} /> : `[${message.type}]`}
				</span>
			</div>
			<IconButton label={t('composer.cancel_reply')} tone="destructive" onClick={onCancel} className="h-6 w-6 rounded-full">
				<IconClose size={14} />
			</IconButton>
		</div>
	);
};
