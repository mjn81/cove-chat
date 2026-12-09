import * as React from 'react';

import type { DoodleProps, DoodleSurface } from '@/components/doodles';
import { cn } from '@/lib/utils';

export interface EmptyStateProps {
	/** An icon element from `@cove/icons`, e.g. `<IconChat />`. Ignored when `illustration` is given. */
	icon?: React.ReactNode;
	/** A doodle component from `@/components/doodles`; drawn about 160px wide, decorative (aria-hidden). */
	illustration?: React.ComponentType<DoodleProps>;
	/** The surface the illustration sits on (its knock-out fills take that colour). Default: the chat area. */
	surface?: DoodleSurface;
	/** Already-translated heading. */
	title: string;
	/** Already-translated explanation. */
	description?: string;
	/** Optional call to action, usually a `Button`. */
	action?: React.ReactNode;
	className?: string;
}

/**
 * Centered placeholder for lists, search results and panels with nothing to
 * show. Mirrors Android's `EmptyState`.
 */
export const EmptyState: React.FC<EmptyStateProps> = ({
	icon,
	illustration: Illustration,
	surface,
	title,
	description,
	action,
	className,
}) => (
	<div
		className={cn(
			'flex flex-col items-center justify-center gap-2 px-6 py-10 text-center',
			className,
		)}
	>
		{Illustration ? (
			<div className="mb-2 w-40 max-w-full sm:w-44" data-testid="empty-state-illustration">
				<Illustration surface={surface} />
			</div>
		) : (
			icon && <div className="text-muted-foreground [&_svg]:size-8">{icon}</div>
		)}
		<p className="text-sm font-semibold text-foreground">{title}</p>
		{description && <p className="max-w-xs text-xs text-muted-foreground">{description}</p>}
		{action && <div className="pt-2">{action}</div>}
	</div>
);
