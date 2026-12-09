import * as React from 'react';
import { IconCornerDownLeft } from '@cove/icons';

import { CountBadge } from '@/components/ui/count-badge';
import { cn } from '@/lib/utils';
import { ROW_GAP_CLASS, ROW_SUBTITLE_CLASS, ROW_TEXT_CLASS } from '@/components/list-row';

interface SearchRowProps {
	leading: React.ReactNode;
	/** Small glyph before the title: the "#" word-mark (see {@link HashMark}) or an icon with `self-center`. */
	titleIcon?: React.ReactNode;
	title: React.ReactNode;
	subtitle: React.ReactNode;
	/** Unread badge or action button, shown before the enter hint. */
	trailing?: React.ReactNode;
	/** Keyboard/hover highlight; also reveals the "press enter" hint. */
	selected: boolean;
	onClick: () => void;
	onHover: () => void;
}

/** One result in the conversation search: avatar, title/subtitle, trailing badge or action. */
export const SearchRow = ({
	leading,
	titleIcon,
	title,
	subtitle,
	trailing,
	selected,
	onClick,
	onHover,
}: SearchRowProps) => (
	<div
		onClick={onClick}
		onMouseEnter={onHover}
		className={cn(
			'flex cursor-pointer items-center justify-between gap-3 rounded-xl px-3 py-2 transition',
			selected ? 'bg-accent text-foreground' : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground',
		)}
	>
		<div className={cn('flex min-w-0 flex-1 items-center', ROW_GAP_CLASS)}>
			<div className="relative flex shrink-0 items-center">{leading}</div>
			<div className={ROW_TEXT_CLASS}>
				<div className="flex items-baseline text-sm font-medium leading-5 text-foreground">
					{titleIcon}
					<span className="truncate">{title}</span>
				</div>
				<div className={cn(ROW_SUBTITLE_CLASS, 'mt-0.5')}>{subtitle}</div>
			</div>
		</div>
		<div className="flex shrink-0 items-center gap-2 self-center">
			{trailing}
			{selected && <IconCornerDownLeft className="h-4 w-4 text-muted-foreground/80 rtl:-scale-x-100" />}
		</div>
	</div>
);

/** The "#" in front of a channel name: a real glyph on the title baseline, spaced like a word. */
export const HashMark = () => (
	<span aria-hidden="true" className="me-1.5 shrink-0 font-normal text-muted-foreground">
		#
	</span>
);

/** Small section heading above a group of results. */
export const SearchSectionTitle = ({ children }: { children: React.ReactNode }) => (
	<div className="flex items-center justify-between px-3 py-1 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
		{children}
	</div>
);

/** Unread-count pill used on conversation rows. */
export const UnreadBadge = ({ count }: { count: number }) => <CountBadge count={count} />;

/** A keyboard key cap used in the shortcut footer. */
export const KeyCap = ({ children }: { children: React.ReactNode }) => (
	<kbd className="pointer-events-none flex h-5 select-none items-center justify-center rounded border border-border/60 bg-muted px-1.5 font-mono text-[10px] font-medium text-muted-foreground">
		{children}
	</kbd>
);
