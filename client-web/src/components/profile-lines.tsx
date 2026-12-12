import React from 'react';

import { cn } from '@/lib/utils';

/** One label over value line of a profile info group. */
export const InfoLine: React.FC<{ label: string; children: React.ReactNode }> = ({ label, children }) => (
	<div className="flex flex-col gap-0.5 py-2.5">
		<span className="text-xs text-muted-foreground">{label}</span>
		<span className="min-w-0 break-words text-sm text-foreground [overflow-wrap:anywhere]">{children}</span>
	</div>
);

/** One tappable line of a profile actions group: icon, label, no box of its own. */
export const ActionLine: React.FC<{
	icon: React.ReactNode;
	onClick: () => void;
	children: React.ReactNode;
	destructive?: boolean;
	disabled?: boolean;
	testId?: string;
}> = ({ icon, onClick, children, destructive, disabled, testId }) => (
	<button
		type="button"
		onClick={onClick}
		disabled={disabled}
		data-testid={testId}
		className={cn(
			'flex w-full items-center gap-3 py-3 text-start text-sm transition-colors hover:bg-accent/50 disabled:opacity-50',
			destructive ? 'text-destructive' : 'text-foreground',
		)}
	>
		<span className="shrink-0">{icon}</span>
		<span className="min-w-0 flex-1 truncate">{children}</span>
	</button>
);
