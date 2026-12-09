import * as React from 'react';

import { cn } from '@/lib/utils';

/** The surface an illustration sits on: its knock-out fills take this colour so the shapes stay hollow. */
export type DoodleSurface = 'background' | 'card' | 'popover' | 'muted' | 'secondary';

export interface DoodleProps {
	/** Surface token the illustration is drawn on (default the chat area). */
	surface?: DoodleSurface;
	className?: string;
	style?: React.CSSProperties;
}

/**
 * Shared frame of the generated illustrations. Ink is `currentColor` (muted text by default), the accent fill is the
 * theme's `--accent-brand`, and the knock-out fill is the surface colour (`--doodle-paper`, which MUST match the
 * surface behind or the shapes render as solid blobs). Decorative: hidden from assistive technology.
 */
export const DoodleSvg: React.FC<DoodleProps & { viewBox: string; children: React.ReactNode }> = ({
	surface = 'background',
	className,
	style,
	viewBox,
	children,
}) => (
	<svg
		xmlns="http://www.w3.org/2000/svg"
		viewBox={viewBox}
		fill="none"
		aria-hidden="true"
		focusable="false"
		className={cn('h-auto max-h-44 w-full text-muted-foreground', className)}
		style={
			{
				'--doodle-accent': 'hsl(var(--accent-brand))',
				'--doodle-paper': `hsl(var(--${surface}))`,
				...style,
			} as React.CSSProperties
		}
	>
		{children}
	</svg>
);
