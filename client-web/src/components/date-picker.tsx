import * as React from 'react';
import { IconCalendar, IconClose } from '@cove/icons';
import { useTranslation } from 'react-i18next';

import { Button } from '@/components/ui/button';
import { Calendar } from '@/components/ui/calendar';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { formatMediumDate, parseIsoDate, toIsoDate } from '@/lib/calendar';
import { cn } from '@/lib/utils';

export interface DatePickerProps {
	/** Selected day as `YYYY-MM-DD`, or `''` for none. */
	value: string;
	onChange: (value: string) => void;
	/** Earliest selectable day, `YYYY-MM-DD`. */
	min?: string;
	/** Latest selectable day, `YYYY-MM-DD`. */
	max?: string;
	/** Already-translated placeholder shown while empty. */
	placeholder?: string;
	disabled?: boolean;
	/** Show a clear button while a value is set. Defaults to true. */
	clearable?: boolean;
	id?: string;
	className?: string;
	'aria-label'?: string;
	'aria-describedby'?: string;
	'aria-invalid'?: boolean;
}

/**
 * Date field: a trigger button showing the formatted day that opens the app's {@link Calendar} in a popover.
 * Picking a day closes the popover and returns focus to the trigger; Escape closes it the same way.
 *
 * @example
 * <DatePicker value={from} max={to} onChange={setFrom} aria-label={t('chat_search.from')} />
 */
export function DatePicker({ value, onChange, min, max, placeholder, disabled, clearable = true, id, className, ...aria }: DatePickerProps) {
	const { t, i18n } = useTranslation();
	const [open, setOpen] = React.useState(false);
	const contentRef = React.useRef<HTMLDivElement>(null);
	const day = parseIsoDate(value);

	return (
		<div className={cn('relative flex min-w-0 items-center', className)}>
			<Popover open={open} onOpenChange={setOpen}>
				<PopoverTrigger asChild>
					<Button
						id={id}
						type="button"
						variant="outline"
						disabled={disabled}
						className={cn('min-w-0 flex-1 justify-start px-3 font-normal', clearable && day && 'pe-9', !day && 'text-muted-foreground')}
						{...aria}
					>
						<IconCalendar />
						<span className="truncate">{day ? formatMediumDate(i18n.language, day) : (placeholder ?? t('common.pick_date'))}</span>
					</Button>
				</PopoverTrigger>
				<PopoverContent
					ref={contentRef}
					className="max-h-[var(--radix-popover-content-available-height)] w-auto overflow-y-auto p-0"
					collisionPadding={8}
					align="start"
					onOpenAutoFocus={(e) => {
						e.preventDefault();
						contentRef.current?.querySelector<HTMLElement>('[role="gridcell"][tabindex="0"]')?.focus();
					}}
				>
					<Calendar
						value={day}
						min={parseIsoDate(min)}
						max={parseIsoDate(max)}
						onSelect={(d) => {
							onChange(toIsoDate(d));
							setOpen(false);
						}}
					/>
				</PopoverContent>
			</Popover>
			{clearable && day && !disabled && (
				<Button
					type="button"
					size="icon"
					variant="ghost"
					className="absolute end-1 h-8 w-8"
					aria-label={t('common.clear')}
					onClick={() => onChange('')}
				>
					<IconClose />
				</Button>
			)}
		</div>
	);
}
