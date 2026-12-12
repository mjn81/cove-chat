import { useTranslation } from 'react-i18next';

import { cn } from '@/lib/utils';

import { VerifiedBadge } from './verified-badge';

interface BotViaProps {
	/** Username of the parent bot. */
	parent: string;
	/** Makes the label a link (to the parent bot's profile). */
	onClick?: () => void;
	className?: string;
}

/** The small "via @parent" label of a sub-bot. */
export function BotVia({ parent, onClick, className }: BotViaProps) {
	const { t } = useTranslation();
	const via = t('bots.via', { parent });
	const title = t('bots.via_title', { parent });
	const base = 'min-w-0 max-w-[9rem] truncate text-[11px] font-normal normal-case leading-4';
	if (onClick) {
		return (
			<button
				type="button"
				title={title}
				onClick={(e) => {
					e.stopPropagation();
					onClick();
				}}
				className={cn(base, 'text-link hover:underline', className)}
			>
				{via}
			</button>
		);
	}
	return (
		<span title={title} className={cn(base, 'text-muted-foreground', className)}>
			{via}
		</span>
	);
}

interface BotBadgeProps {
	className?: string;
	/** Username of the parent bot when this is a sub-bot: a small "via @parent" label is shown after the badge. */
	parent?: string;
	/** Makes the "via @parent" label a link (to the parent bot's profile). */
	onParentClick?: () => void;
	/** An official bot: the verified badge goes right before the BOT tag. */
	verified?: boolean;
	/** Makes the BOT tag itself a link (to this account's profile). */
	onClick?: () => void;
	/** Leaves the "via @parent" label out; the caller shows it with {@link BotVia} somewhere else (narrow lists). */
	hideVia?: boolean;
}

/**
 * The BOT badge shown next to every bot name (messages, members, profile). Flat on purpose: only bot message
 * buttons and the action menu use the glass style. A sub-bot also gets "via @parent".
 */
export function BotBadge({ className, parent, onParentClick, verified, hideVia, onClick }: BotBadgeProps) {
	const { t } = useTranslation();
	const showVia = Boolean(parent) && !hideVia;
	const tagClass = cn(
		'inline-flex shrink-0 select-none items-center rounded-sm bg-primary px-1.5 text-[10px] font-bold uppercase leading-4 tracking-wide text-primary-foreground',
		onClick && 'cursor-pointer hover:opacity-90',
		!verified && !showVia && className,
	);
	const tag = onClick ? (
		<button
			type="button"
			onClick={(e) => {
				e.stopPropagation();
				onClick();
			}}
			className={tagClass}
		>
			{t('bots.badge')}
		</button>
	) : (
		<span className={tagClass}>{t('bots.badge')}</span>
	);
	const badge = verified ? (
		<span className={cn('inline-flex shrink-0 items-center gap-1', !showVia && className)}>
			<VerifiedBadge />
			{tag}
		</span>
	) : (
		tag
	);
	if (!showVia || !parent) return badge;
	return (
		<span className={cn('inline-flex min-w-0 items-center gap-1.5', className)}>
			{badge}
			<BotVia parent={parent} onClick={onParentClick} />
		</span>
	);
}
