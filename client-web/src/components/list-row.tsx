import * as React from 'react';

import { cn } from '@/lib/utils';

/** Avatar-to-text gap of every list row (12px). */
export const ROW_GAP_CLASS = 'gap-3';
/** Title: 20px line. */
export const ROW_TITLE_CLASS = 'block truncate text-sm font-medium leading-5 text-foreground';
/** Subtitle: 16px line, 2px under the title. */
export const ROW_SUBTITLE_CLASS = 'mt-0.5 block truncate text-xs leading-4 text-muted-foreground';
/** Title + subtitle as one block that is centred against the avatar (the row is `items-center`). */
export const ROW_TEXT_CLASS = 'flex min-w-0 flex-1 flex-col justify-center';

export interface ListRowProps {
	/** Avatar, icon or status indicator shown at the start. */
	leading?: React.ReactNode;
	/** Already-translated or user-provided primary text; truncates. */
	title: React.ReactNode;
	/** Secondary line (last message, role, status); truncates. */
	subtitle?: React.ReactNode;
	/** Badge, timestamp or action buttons shown at the end. */
	trailing?: React.ReactNode;
	/** Makes the whole row a button. Omit for a static row (e.g. one with its own action buttons). */
	onClick?: () => void;
	/** Highlights the row as the current selection (active channel, picked member). */
	selected?: boolean;
	className?: string;
}

/**
 * Standard list item for channels, members, friends, search results and
 * pickers. Same anatomy as Android's `CoveListRow`: leading, title/subtitle,
 * trailing.
 *
 * @example
 * <ListRow leading={<Avatar userId={u.id} />} title={u.username} subtitle={role}
 *   onClick={() => select(u.id)} selected={selectedId === u.id} />
 */
export const ListRow: React.FC<ListRowProps> = ({
	leading,
	title,
	subtitle,
	trailing,
	onClick,
	selected,
	className,
}) => {
	const classes = cn(
		`flex w-full items-center ${ROW_GAP_CLASS} rounded-md px-2 py-1.5 text-start`,
		onClick && 'cursor-pointer transition-colors hover:bg-hover',
		selected && 'bg-selected',
		className,
	);
	const content = (
		<>
			{leading && <span className="flex shrink-0 items-center">{leading}</span>}
			<span className={ROW_TEXT_CLASS}>
				<span className={ROW_TITLE_CLASS}>{title}</span>
				{subtitle && <span className={ROW_SUBTITLE_CLASS}>{subtitle}</span>}
			</span>
			{trailing && <span className="flex shrink-0 items-center gap-1">{trailing}</span>}
		</>
	);

	return onClick ? (
		<button type="button" onClick={onClick} aria-pressed={selected} className={classes}>
			{content}
		</button>
	) : (
		<div className={classes}>{content}</div>
	);
};
