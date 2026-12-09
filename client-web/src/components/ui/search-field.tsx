import * as React from 'react';
import { IconClose, IconSearch } from '@cove/icons';

import { cn } from '@/lib/utils';

/**
 * The look of a search field, shared by the real input below and by launcher buttons that only open a search
 * (the sidebar's Ctrl+K box): a slim 36px pill on the secondary surface, like Telegram's.
 */
export const searchFieldClass =
	'flex h-9 min-w-0 items-center gap-2 rounded-full border border-field hover:border-input bg-secondary px-3 text-sm text-foreground transition-shadow focus-within:border-ring focus-within:ring-1 focus-within:ring-ring';

export interface SearchFieldProps extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'onChange' | 'value' | 'type'> {
	value: string;
	onValueChange: (value: string) => void;
	/** Accessible name of the small clear button; it is hidden while the field is empty. */
	clearLabel: string;
	/** Runs after the clear button emptied the field (the input keeps focus). Defaults to nothing. */
	onClear?: () => void;
	/** Content after the text, before the clear button (a result counter, for example). */
	trailing?: React.ReactNode;
	/** Class of the outer pill. */
	className?: string;
}

/**
 * Slim search field: magnifier, borderless input and a small circular clear button inside the field.
 * The clear button empties the field and keeps the focus in it. Logical spacing only, so it mirrors in RTL.
 *
 * @example
 * <SearchField value={q} onValueChange={setQ} placeholder={t('x')} aria-label={t('x')} clearLabel={t('common.clear')} />
 */
export const SearchField = React.forwardRef<HTMLInputElement, SearchFieldProps>(
	({ value, onValueChange, clearLabel, onClear, trailing, className, ...input }, forwardedRef) => {
		const own = React.useRef<HTMLInputElement | null>(null);
		const setRef = React.useCallback(
			(el: HTMLInputElement | null) => {
				own.current = el;
				if (typeof forwardedRef === 'function') forwardedRef(el);
				else if (forwardedRef) forwardedRef.current = el;
			},
			[forwardedRef],
		);
		return (
			<div className={cn(searchFieldClass, 'text-muted-foreground', className)}>
				<IconSearch className="h-4 w-4 shrink-0" aria-hidden />
				<input
					ref={setRef}
					type="text"
					autoComplete="off"
					autoCorrect="off"
					autoCapitalize="none"
					spellCheck={false}
					{...input}
					value={value}
					onChange={(e) => onValueChange(e.target.value)}
					className="h-full min-w-0 flex-1 border-none bg-transparent p-0 text-sm text-foreground shadow-none outline-none placeholder:text-muted-foreground focus:outline-none focus:ring-0 focus-visible:outline-none focus-visible:ring-0"
				/>
				{trailing}
				{value && (
					<button
						type="button"
						aria-label={clearLabel}
						title={clearLabel}
						// Keeps the focus in the input, so clearing does not blur it (which would close a search box).
						onMouseDown={(e) => e.preventDefault()}
						onClick={() => {
							onValueChange('');
							onClear?.();
							own.current?.focus();
						}}
						className="flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center rounded-full bg-muted-foreground/30 text-secondary transition-colors hover:bg-muted-foreground/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/60"
					>
						<IconClose className="h-3 w-3" strokeWidth={3} aria-hidden />
					</button>
				)}
			</div>
		);
	},
);
SearchField.displayName = 'SearchField';
