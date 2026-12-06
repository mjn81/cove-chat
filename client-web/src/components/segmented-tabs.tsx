import { cn } from '@/lib/utils';

export interface SegmentedTabsProps<T extends string> {
	value: T;
	onChange: (value: T) => void;
	/** Already-translated options in display order. */
	options: ReadonlyArray<{ id: T; label: string }>;
	/** Accessible name of the tab list. */
	label: string;
	className?: string;
}

/** iOS-style segmented control: a muted track with the selected segment raised on it. */
export function SegmentedTabs<T extends string>({ value, onChange, options, label, className }: SegmentedTabsProps<T>) {
	return (
		<div role="tablist" aria-label={label} className={cn('flex gap-0.5 rounded-lg bg-accent/70 p-0.5', className)}>
			{options.map((o) => (
				<button
					key={o.id}
					type="button"
					role="tab"
					aria-selected={value === o.id}
					onClick={() => onChange(o.id)}
					className={cn(
						'min-w-0 flex-1 truncate rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
						'focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary',
						value === o.id
							? 'bg-background text-foreground shadow-sm'
							: 'text-muted-foreground hover:text-foreground',
					)}
				>
					{o.label}
				</button>
			))}
		</div>
	);
}
