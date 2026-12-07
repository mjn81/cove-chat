import type { ReactNode } from 'react';

import { cn } from '@/lib/utils';

interface SettingsSectionProps {
	/** Already-translated label shown above the group, outside it. */
	label?: string;
	destructive?: boolean;
	className?: string;
	children: ReactNode;
}

/**
 * One grouped list in the Apple-settings style: a small label outside, then a single rounded group whose rows are
 * split by hairlines. Never nest another card inside it.
 */
export function SettingsSection({ label, destructive, className, children }: SettingsSectionProps) {
	return (
		<section className={cn('space-y-2', className)}>
			{label && (
				<h3
					className={cn(
						'px-1 text-[11px] font-bold uppercase tracking-wider',
						destructive ? 'text-destructive' : 'text-muted-foreground',
					)}
				>
					{label}
				</h3>
			)}
			<div className="divide-y divide-border/60 overflow-hidden rounded-xl bg-card">{children}</div>
		</section>
	);
}

/** A row of a {@link SettingsSection}: label on the start side, control on the end side. */
export function SettingsRow({ className, children }: { className?: string; children: ReactNode }) {
	return (
		<div className={cn('flex min-h-[44px] items-center gap-3 px-4 py-2 focus-within:bg-accent/30', className)}>
			{children}
		</div>
	);
}
