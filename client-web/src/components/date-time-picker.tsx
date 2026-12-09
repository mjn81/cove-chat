import * as React from 'react';
import { IconCalendar, IconClose } from '@cove/icons';
import { useTranslation } from 'react-i18next';

import { Button } from '@/components/ui/button';
import { Calendar } from '@/components/ui/calendar';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { TimePicker } from '@/components/time-picker';
import { formatMediumDateTime } from '@/lib/calendar';
import { pickDay, withTime } from '@/lib/date-time';
import { cn } from '@/lib/utils';

export interface DateTimePickerProps {
	/** Selected moment, or `undefined` for none. */
	value: Date | undefined;
	onChange: (value: Date | undefined) => void;
	/** Earlier days are disabled. */
	minDate?: Date;
	/** Later days are disabled. */
	maxDate?: Date;
	/** Time used when a day is picked before any time was chosen. Defaults to 12:00. */
	defaultTime?: readonly [number, number];
	/** Already-translated placeholder shown while empty. */
	placeholder?: string;
	disabled?: boolean;
	/** Show a clear button when a value is set (for optional fields). Defaults to true. */
	clearable?: boolean;
	/** Passed to the trigger so a `FormField` label points at it. */
	id?: string;
	className?: string;
	'aria-describedby'?: string;
	'aria-invalid'?: boolean;
}

/**
 * Date + time field built from the app's `Calendar`, `Popover` and `TimePicker`.
 * Picking a day keeps the chosen time; changing the time keeps the day.
 * Follows the app language and text direction.
 *
 * @example
 * <FormField label={t('admin.invites.expires')}>
 *   {(c) => <DateTimePicker {...c} value={date} onChange={setDate} minDate={new Date()} />}
 * </FormField>
 */
export function DateTimePicker({
	value,
	onChange,
	minDate,
	maxDate,
	defaultTime = [12, 0],
	placeholder,
	disabled,
	clearable = true,
	id,
	className,
	...aria
}: DateTimePickerProps) {
	const { t, i18n } = useTranslation();
	const [open, setOpen] = React.useState(false);
	const contentRef = React.useRef<HTMLDivElement>(null);

	const label = value ? formatMediumDateTime(i18n.language, value) : (placeholder ?? t('common.pick_date_time'));

	const setTimePart = (hours: number, minutes: number) => onChange(withTime(value ?? new Date(), hours, minutes));

	return (
		<div className={cn('flex items-center gap-1', className)}>
			<Popover open={open} onOpenChange={setOpen}>
				<PopoverTrigger asChild>
					<Button
						id={id}
						type="button"
						variant="outline"
						disabled={disabled}
						className={cn('flex-1 justify-start font-normal', !value && 'text-muted-foreground')}
						{...aria}
					>
						<IconCalendar />
						<span className="truncate">{label}</span>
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
						value={value}
						defaultMonth={value ?? minDate}
						min={minDate}
						max={maxDate}
						onSelect={(day) => onChange(pickDay(day, value, defaultTime))}
					/>
					<div className="flex items-center gap-2 border-t border-border p-3">
						<TimePicker
							hours={value?.getHours() ?? defaultTime[0]}
							minutes={value?.getMinutes() ?? defaultTime[1]}
							onChange={setTimePart}
						/>
						<Button type="button" size="sm" className="ms-auto" onClick={() => setOpen(false)}>
							{t('common.done')}
						</Button>
					</div>
				</PopoverContent>
			</Popover>
			{clearable && value && !disabled && (
				<Button type="button" size="icon" variant="ghost" aria-label={t('common.clear')} onClick={() => onChange(undefined)}>
					<IconClose />
				</Button>
			)}
		</div>
	);
}
