import { AlertCircle, CheckCheck, Clock } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import type { Message } from '@/types/api';
import { deliveryReasonKey } from '../utils/federation';

/** How far one of the user's own messages got towards the other server. */
export function DeliveryStatus({ msg, domain }: { msg: Pick<Message, 'delivery' | 'delivery_error'>; domain: string }) {
	const { t } = useTranslation();
	if (msg.delivery === 'delivered') {
		const label = t('federation.delivery.delivered', { domain });
		return (
			<div className="mt-0.5 flex text-muted-foreground/70" title={label}>
				<CheckCheck size={12} aria-hidden />
				<span className="sr-only">{label}</span>
			</div>
		);
	}
	if (msg.delivery === 'pending') {
		return (
			<div className="mt-0.5 flex items-center gap-1 text-[10px] text-muted-foreground">
				<Clock size={10} aria-hidden />
				<span>{t('federation.delivery.pending', { domain })}</span>
			</div>
		);
	}
	if (msg.delivery === 'failed') {
		return (
			<div className="mt-0.5 flex items-center gap-1 text-[10px] text-destructive" role="status">
				<AlertCircle size={10} aria-hidden />
				<span>
					{t('federation.delivery.failed', { domain })} {t(deliveryReasonKey(msg.delivery_error))}
				</span>
			</div>
		);
	}
	return null;
}
