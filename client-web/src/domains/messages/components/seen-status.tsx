import { useState } from 'react';
import { IconAlertCircle, IconCheck, IconCheckCheck, IconClock } from '@cove/icons';
import { useTranslation } from 'react-i18next';
import { Avatar } from '@/components/Avatar';
import { MAX_SEEN_NAMES, type SeenInfo } from '../utils/seen';

/** How many reader avatars the summary stacks before collapsing the rest into +N. */
const STACK_SHOWN = 3;

interface SeenStatusProps {
	info: SeenInfo;
	/** Display name of a member. */
	nameOf: (userId: string) => string;
	/** Avatar of a member, for the little stack in the summary. */
	avatarOf?: (userId: string) => string | undefined;
	/** Float to the end of the message's last text line (text bubbles) or sit in a block of its own. */
	inline?: boolean;
	/** Drawn inside a message bubble (own tick colour, text colour otherwise) or over a picture (inherits the overlay text colour). */
	tone?: 'bubble' | 'overlay';
}

/** Wraps a name in first-strong isolates so a name in another script cannot reorder the sentence around it (RTL-safe). */
const isolate = (s: string) => `⁨${s}⁩`;

function whenLabel(at: number): string {
	return new Date(at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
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

/** "Seen by Alice, Bob" (or "Seen by 5") under the newest seen message; tapping it lists who and when. */
export function SeenSummary({ info, nameOf, avatarOf }: Omit<SeenStatusProps, 'inline' | 'tone'>) {
	const { t } = useTranslation();
	const [open, setOpen] = useState(false);
	const n = info.seenBy.length;
	if (n === 0) return null;
	const names = info.seenBy.map((r) => isolate(nameOf(r.userId)));
	const label = n <= MAX_SEEN_NAMES ? t('seen.seen_by_names', { names: names.join(', ') }) : t('seen.seen_by_count', { count: n });
	const shown = info.seenBy.slice(0, STACK_SHOWN);
	return (
		<div className="mt-0.5 text-[10px] leading-none text-muted-foreground/80" data-testid="seen-summary">
			<button
				type="button"
				onClick={() => setOpen((o) => !o)}
				aria-expanded={open}
				title={label}
				className="inline-flex h-[18px] cursor-pointer select-none items-center gap-1 rounded-full pe-1 text-start outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
			>
				<IconCheckCheck size={11} className="text-tick" aria-hidden />
				<span className="flex items-center" aria-hidden>
					{shown.map((r, i) => (
						<Avatar
							key={r.userId}
							userId={r.userId}
							avatarId={avatarOf?.(r.userId)}
							size={14}
							className={`ring-1 ring-background ${i > 0 ? '-ms-1' : ''}`}
						/>
					))}
					{n > shown.length && <span className="ms-1 tabular-nums">+{n - shown.length}</span>}
				</span>
				<span className="sr-only">{label}</span>
			</button>
			{open && (
				<ul className="mt-0.5 space-y-0.5">
					{info.seenBy.map((r, i) => (
						<li key={r.userId}>{t('seen.row', { name: names[i], time: whenLabel(r.at) })}</li>
					))}
				</ul>
			)}
		</div>
	);
}
