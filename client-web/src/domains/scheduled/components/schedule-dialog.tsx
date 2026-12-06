import { useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { DateTimePicker } from '@/components/date-time-picker';
import { FormField } from '@/components/form-field';
import { ModalShell } from '@/components/modal-shell';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { formatMediumDateTime } from '@/lib/calendar';
import { cn } from '@/lib/utils';
import { MAX_AHEAD_MS, MIN_LEAD_MS, quickChoices, validateSendAt } from '../utils/scheduled';

interface ScheduleDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** The message text. Shown read-only as a preview, or in a textarea when `editableText`. */
	text: string;
	editableText?: boolean;
	/** The time to start from (editing); a new schedule starts empty. */
	initialAt?: Date;
	/** Dialog title and confirm label ("Schedule" for a new one, "Save" when editing). */
	mode?: 'create' | 'edit';
	/** Resolves true when it worked (the dialog then closes). */
	onConfirm: (at: Date, text: string) => Promise<boolean>;
}

/**
 * Asks when to send a message: quick choices (in 1 hour, tonight, tomorrow) and the date and time picker. Times
 * closer than the server's one-minute minimum (with a margin) or further than a year are refused here.
 */
export function ScheduleDialog(props: ScheduleDialogProps) {
	// The form is mounted only while open, so every opening starts from the given text and time.
	return props.open ? <ScheduleForm {...props} /> : null;
}

function ScheduleForm({ onOpenChange, text, editableText = false, initialAt, mode = 'create', onConfirm }: ScheduleDialogProps) {
	const { t, i18n } = useTranslation();
	const [at, setAt] = useState<Date | undefined>(initialAt);
	const [body, setBody] = useState(text);
	const [busy, setBusy] = useState(false);
	// "Now" is taken when the dialog opens (and refreshed each half minute) so the choices and the check stay current.
	const [now, setNow] = useState(() => new Date());

	useEffect(() => {
		const timer = setInterval(() => setNow(new Date()), 30_000);
		return () => clearInterval(timer);
	}, []);

	const choices = useMemo(() => quickChoices(now), [now]);
	const problem = at ? validateSendAt(at, now) : null;
	const empty = editableText && body.trim() === '';
	const canConfirm = !!at && !problem && !empty && !busy;

	const timeOnly = (d: Date) => new Intl.DateTimeFormat(i18n.language, { hour: '2-digit', minute: '2-digit' }).format(d);
	const label = (id: 'hour' | 'tonight' | 'tomorrow', d: Date) =>
		id === 'hour' ? t('scheduled.quick.hour') : t(`scheduled.quick.${id}`, { time: timeOnly(d) });

	const submit = async () => {
		if (!at || !canConfirm) return;
		setBusy(true);
		try {
			if (await onConfirm(at, editableText ? body.trim() : text)) onOpenChange(false);
		} finally {
			setBusy(false);
		}
	};

	return (
		<ModalShell
			open
			onOpenChange={(o) => !busy && onOpenChange(o)}
			title={mode === 'edit' ? t('scheduled.edit_title') : t('scheduled.dialog_title')}
			description={t('scheduled.dialog_hint')}
			size="sm"
			footer={
				<>
					<Button type="button" variant="ghost" onClick={() => onOpenChange(false)} disabled={busy}>
						{t('common.cancel')}
					</Button>
					<Button type="button" onClick={submit} disabled={!canConfirm}>
						{mode === 'edit' ? t('common.save') : t('scheduled.confirm')}
					</Button>
				</>
			}
		>
			<div className="space-y-4">
				{editableText ? (
					<FormField label={t('scheduled.message')}>
						{(c) => <Textarea {...c} value={body} onChange={(e) => setBody(e.target.value)} rows={4} dir="auto" className="max-h-48 resize-y" />}
					</FormField>
				) : (
					<p
						dir="auto"
						className="line-clamp-3 whitespace-pre-wrap break-words rounded-md border border-border bg-secondary px-3 py-2 text-sm text-foreground"
					>
						{text}
					</p>
				)}

				<div className="flex flex-wrap gap-2" role="group" aria-label={t('scheduled.quick.label')}>
					{choices.map((c) => {
						const selected = at?.getTime() === c.at.getTime();
						return (
							<Button
								key={c.id}
								type="button"
								size="sm"
								variant={selected ? 'default' : 'outline'}
								className={cn('rounded-full')}
								aria-pressed={selected}
								onClick={() => setAt(c.at)}
							>
								{label(c.id, c.at)}
							</Button>
						);
					})}
				</div>

				<FormField label={t('scheduled.send_at')}>
					{(c) => (
						<DateTimePicker
							{...c}
							value={at}
							onChange={setAt}
							minDate={new Date(now.getTime() + MIN_LEAD_MS)}
							maxDate={new Date(now.getTime() + MAX_AHEAD_MS)}
							defaultTime={[(now.getHours() + 1) % 24, 0]}
							placeholder={t('scheduled.pick')}
							clearable={false}
							aria-invalid={!!problem}
						/>
					)}
				</FormField>

				{problem ? (
					<p role="alert" className="text-sm text-destructive">
						{t(`scheduled.error.${problem}`)}
					</p>
				) : (
					at && <p className="text-sm text-muted-foreground">{t('scheduled.will_send', { time: formatMediumDateTime(i18n.language, at) })}</p>
				)}
			</div>
		</ModalShell>
	);
}
