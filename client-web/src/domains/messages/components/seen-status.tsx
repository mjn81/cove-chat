import { IconAlertCircle, IconCheck, IconCheckCheck, IconClock } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';
import { isolate, whenLabel } from '../utils/seen-format';
import type { SeenInfo } from '../utils/seen';

interface SeenStatusProps {
	info: SeenInfo;
	/** Display name of a member. */
	nameOf: (userId: string) => string;
	/** Float to the end of the message's last text line (text bubbles) or sit in a block of its own. */
	inline?: boolean;
	/** Drawn inside a message bubble (own tick colour, text colour otherwise) or over a picture (inherits the overlay text colour). */
	tone?: 'bubble' | 'overlay';
}

/**
 * "Sent" (one tick) or "Seen" (two ticks) on one of the user's own messages in a direct message or small group.
 * Hovering the ticks lists who saw it and when.
 */
export function SeenTicks({ info, nameOf, inline = true, tone }: Omit<SeenStatusProps, 'info'> & { info?: SeenInfo }) {
	const { t } = useTranslation();
	const seen = !!info && info.seenBy.length > 0;
	const label =
		info && seen
			? info.seenBy.map((r) => t('seen.row', { name: isolate(nameOf(r.userId)), time: whenLabel(r.at) })).join('\n')
			: t('seen.sent');
	const Icon = seen ? IconCheckCheck : IconCheck;
	return (
		<span
			className={`${tone === 'overlay' ? '' : seen ? 'text-tick' : tone === 'bubble' ? 'opacity-80' : 'text-muted-foreground/70'} ${inline ? 'float-end relative top-[2px] ms-1 inline-flex select-none' : tone ? 'flex' : 'mt-0.5 flex'}`}
			title={label}
			data-testid="seen-ticks"
			data-seen={seen ? 'true' : 'false'}
		>
			<Icon size={12} aria-hidden />
			<span className="sr-only">{seen ? t('seen.seen') : t('seen.sent')}</span>
		</span>
	);
}

/**
 * The status mark in the time row of one of the user's own messages: a clock while it is being sent, an error mark when
 * sending failed (the row below the bubble has the retry button), otherwise one tick for "sent" or two for "seen". Chats
 * without a read signal (channels and large groups, the saved chat, read receipts turned off) always show one tick.
 */
export function OwnStatus({
	pending,
	seen,
	nameOf,
	inline = true,
	tone,
}: {
	pending?: 'sending' | 'failed';
	seen?: SeenInfo;
	nameOf: (userId: string) => string;
	inline?: boolean;
	tone?: 'bubble' | 'overlay';
}) {
	const { t } = useTranslation();
	if (pending) {
		const failed = pending === 'failed';
		const Icon = failed ? IconAlertCircle : IconClock;
		return (
			<span
				className={`${failed ? 'text-destructive' : tone === 'overlay' ? '' : 'opacity-80'} ${inline ? 'float-end relative top-[2px] ms-1 inline-flex select-none' : 'flex'}`}
				data-testid="message-status"
				data-status={pending}
			>
				<Icon size={12} aria-hidden />
				<span className="sr-only">{failed ? t('chat.send_failed') : t('chat.sending')}</span>
			</span>
		);
	}
	return <SeenTicks info={seen} nameOf={nameOf} inline={inline} tone={tone} />;
}
