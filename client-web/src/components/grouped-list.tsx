import * as React from 'react';

import { cn } from '@/lib/utils';

export interface GroupedSectionProps {
	/** Already-translated section label, drawn outside the group (small, muted, uppercase). */
	title?: string;
	/** Optional explanation under the group. */
	footer?: React.ReactNode;
	/**
	 * Surface of the group. Use `card` on a page that sits on `--background` (settings pages) and `background` inside
	 * a dialog or panel that already sits on `--card`, so the group always reads one step away from what is behind it.
	 */
	tone?: 'card' | 'background';
	className?: string;
	children: React.ReactNode;
}

/**
 * Apple Settings-style grouped inset list: ONE rounded surface, hairline separators between the rows, and the section
 * label outside it. Rows are plain children (no borders or backgrounds of their own); never put another bordered or
 * filled box inside a group.
 *
 * @example
 * <GroupedSection title={t('settings.privacy')}>
 *   <SwitchRow title="..." checked={on} onCheckedChange={setOn} />
 * </GroupedSection>
 */
export const GroupedSection: React.FC<GroupedSectionProps> = ({
	title,
	footer,
	tone = 'card',
	className,
	children,
}) => (
	<section className={cn('flex min-w-0 flex-col gap-1.5', className)}>
		{title && (
			<h3 className="px-4 text-xs font-medium uppercase tracking-wide text-muted-foreground">{title}</h3>
		)}
		<div
			className={cn(
				'overflow-hidden rounded-xl',
				tone === 'card' ? 'bg-card' : 'bg-background',
				'[&>*]:px-4 [&>*+*]:border-t [&>*+*]:border-border/60',
			)}
		>
			{children}
		</div>
		{footer && <p className="px-4 text-xs text-muted-foreground">{footer}</p>}
	</section>
);
