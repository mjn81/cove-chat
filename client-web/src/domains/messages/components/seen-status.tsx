import { useState } from 'react';
import { Check, CheckCheck } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { MAX_SEEN_NAMES, type SeenInfo } from '../utils/seen';

interface SeenStatusProps {
	info: SeenInfo;
	/** Display name of a member. */
	nameOf: (userId: string) => string;
	/** Float to the end of the message's last text line (text bubbles) or sit in a block of its own. */
	inline?: boolean;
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
export function SeenTicks({ info, nameOf, inline = true }: SeenStatusProps) {
	const { t } = useTranslation();
	const seen = info.seenBy.length > 0;
	const label = seen
		? info.seenBy.map((r) => t('seen.row', { name: isolate(nameOf(r.userId)), time: whenLabel(r.at) })).join('\n')
		: t('seen.sent');
	const Icon = seen ? CheckCheck : Check;
	return (
		<span
			className={`${seen ? 'text-primary' : 'text-muted-foreground/70'} ${inline ? 'float-end relative top-[2px] ms-1 inline-flex select-none' : 'mt-0.5 flex'}`}
			title={label}
			data-testid="seen-ticks"
			data-seen={seen ? 'true' : 'false'}
		>
			<Icon size={12} aria-hidden />
			<span className="sr-only">{seen ? t('seen.seen') : t('seen.sent')}</span>
		</span>
	);
}

/** "Seen by Alice, Bob" (or "Seen by 5") under the newest seen message; tapping it lists who and when. */
export function SeenSummary({ info, nameOf }: Omit<SeenStatusProps, 'inline'>) {
	const { t } = useTranslation();
	const [open, setOpen] = useState(false);
	const n = info.seenBy.length;
	if (n === 0) return null;
	const names = info.seenBy.map((r) => isolate(nameOf(r.userId)));
	return (
		<div className="mt-0.5 text-[11px] text-muted-foreground" data-testid="seen-summary">
			<button
				type="button"
				onClick={() => setOpen((o) => !o)}
				aria-expanded={open}
				className="select-none cursor-pointer hover:underline text-start"
			>
				{n <= MAX_SEEN_NAMES
					? t('seen.seen_by_names', { names: names.join(', ') })
					: t('seen.seen_by_count', { count: n })}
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
