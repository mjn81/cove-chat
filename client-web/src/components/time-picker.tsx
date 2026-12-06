import { useTranslation } from 'react-i18next';

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { formatNumber } from '@/lib/calendar';
import { minuteOptions } from '@/lib/date-time';

export interface TimePickerProps {
	hours: number;
	minutes: number;
	onChange: (hours: number, minutes: number) => void;
	disabled?: boolean;
}

/** Hour and minute selectors (24-hour, minutes in 5-minute steps plus the current value) in the app's Select style. */
export function TimePicker({ hours, minutes, onChange, disabled }: TimePickerProps) {
	const { t, i18n } = useTranslation();
	const pad = (n: number) => (n < 10 ? formatNumber(i18n.language, 0) : '') + formatNumber(i18n.language, n);
	return (
		<div className="flex items-center gap-2" dir="ltr">
			<Select value={String(hours)} disabled={disabled} onValueChange={(h) => onChange(Number(h), minutes)}>
				<SelectTrigger aria-label={t('common.hour')} className="w-20">
					<SelectValue />
				</SelectTrigger>
				<SelectContent className="max-h-60">
					{Array.from({ length: 24 }, (_, h) => (
						<SelectItem key={h} value={String(h)}>
							{pad(h)}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
			<span aria-hidden="true">:</span>
			<Select value={String(minutes)} disabled={disabled} onValueChange={(m) => onChange(hours, Number(m))}>
				<SelectTrigger aria-label={t('common.minute')} className="w-20">
					<SelectValue />
				</SelectTrigger>
				<SelectContent className="max-h-60">
					{minuteOptions(minutes).map((m) => (
						<SelectItem key={m} value={String(m)}>
							{pad(m)}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
		</div>
	);
}
