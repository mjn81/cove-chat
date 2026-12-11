import { IconAlertCircle, IconCheckCheck, IconClock } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';

import type { Message } from '@/types/api';
import { deliveryReasonKey } from '../utils/federation';

/**
 * How far one of the user's own messages got towards the other server.
 *
 * Renders floated to the end of the message's last text line (WhatsApp-style) by default; `inline={false}`
 * renders the block form under the bubble, used for messages without a text flow (files, voice, video).
 */
export function DeliveryStatus({
	msg,
	domain,
	inline = true,
	tone,
}: {
	msg: Pick<Message, 'delivery' | 'delivery_error'>;
	domain: string;
	inline?: boolean;
	/** Inside a message bubble or over a picture: the colour follows the surrounding text. */
	tone?: 'bubble' | 'overlay';
}) {
	const { t } = useTranslation();
	if (msg.delivery === 'delivered') {
		const label = t('federation.delivery.delivered', { domain });
		return (
			<span
				className={`${tone ? (tone === 'bubble' ? 'opacity-80' : '') : 'text-muted-foreground/70'} ${inline ? 'float-end relative top-[2px] ms-1 inline-flex select-none' : tone ? 'flex' : 'mt-0.5 flex'}`}
				title={label}
			>
				<IconCheckCheck size={12} aria-hidden />
				<span className="sr-only">{label}</span>
			</span>
		);
	}
	if (msg.delivery === 'pending') {
		return (
			<span
				className={`text-[10px] ${tone ? '' : 'text-muted-foreground'} ${inline ? 'float-end relative top-[1px] ms-1 inline-flex max-w-[70%] select-none items-center gap-1' : 'mt-0.5 flex items-center gap-1'}`}
				title={t('federation.delivery.pending', { domain })}
			>
				<IconClock size={10} aria-hidden className="shrink-0" />
				<span>{t('federation.delivery.pending', { domain })}</span>
			</span>
		);
	}
	if (msg.delivery === 'failed') {
		const label = `${t('federation.delivery.failed', { domain })} ${t(deliveryReasonKey(msg.delivery_error))}`;
		return (
			<span
				role="status"
				title={label}
				className={`text-[10px] text-destructive ${inline ? 'float-end relative top-[1px] ms-1 inline-flex max-w-[70%] select-none items-center gap-1' : 'mt-0.5 flex items-center gap-1'}`}
			>
				<IconAlertCircle size={10} aria-hidden className="shrink-0" />
				<span>{label}</span>
			</span>
		);
	}
	return null;
}
