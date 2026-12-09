import type { CSSProperties, ReactNode } from 'react';

import { cn } from '@/lib/utils';

/** Counts above this show as "99+" so a badge never outgrows its row. */
export const BADGE_MAX = 99;

/** The text of a count badge: the number, or "99+" above the cap. */
export function badgeLabel(count: number, max = BADGE_MAX): string {
	return count > max ? `${max}+` : String(Math.max(0, Math.trunc(count)));
}

const TONES = {
	primary: 'bg-primary text-primary-foreground',
	/** Unread counts: the palette's accent (coral in Tidewater). */
	brand: 'bg-accent-brand text-accent-brand-foreground',
	muted: 'bg-muted-foreground text-background',
	success: 'bg-success text-success-foreground',
} as const;

// Lining, tabular numerals: every digit has the same width and sits on the baseline at cap height, so "1" is not
// narrower or lower than "8" and a two-digit count is as wide as two cells.
const NUMERALS: CSSProperties = { fontVariantNumeric: 'lining-nums tabular-nums', fontFeatureSettings: '"lnum" 1, "tnum" 1' };

interface CountBadgeProps {
	/** The number to show. Ignored when `children` is given (for example the "@" mention mark). */
	count?: number;
	children?: ReactNode;
	tone?: keyof typeof TONES;
	className?: string;
	'data-testid'?: string;
}

/**
 * The small round count used for unread messages and mentions. One character is a circle; two or more is a pill with
 * equal side padding. The line box is exactly the font size (leading-none) and the glyph is centred in it with
 * `items-center`; digits have no descenders, so the cap-height box is centred on the badge instead of the em box,
 * which is what makes the number look centred to the eye and not just mathematically centred.
 */
export function CountBadge({ count, children, tone = 'primary', className, ...rest }: CountBadgeProps) {
	const label = children ?? badgeLabel(count ?? 0);
	const single = typeof label === 'string' ? label.length === 1 : true;
	return (
		<span
			data-testid={rest['data-testid']}
			data-shape={single ? 'circle' : 'pill'}
			className={cn(
				'inline-flex h-[18px] min-w-[18px] shrink-0 select-none items-center justify-center rounded-full text-[11px] font-semibold leading-none',
				single ? 'px-0' : 'px-[5px]',
				TONES[tone],
				className,
			)}
			style={NUMERALS}
		>
			<span className="block leading-none [text-box:trim-both_cap_alphabetic]">{label}</span>
		</span>
	);
}
