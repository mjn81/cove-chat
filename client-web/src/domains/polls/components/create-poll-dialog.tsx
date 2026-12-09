import { useState } from 'react';
import { IconClose, IconPlus } from '@cove/icons';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { DateTimePicker } from '@/components/date-time-picker';
import { FormField } from '@/components/form-field';
import { ModalShell } from '@/components/modal-shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import type { PollSettings } from '@/types/api';
import {
	MAX_OPTION_LENGTH,
	MAX_POLL_OPTIONS,
	MAX_QUESTION_LENGTH,
	MIN_POLL_OPTIONS,
	buildPoll,
	type PollDraftError,
} from '../utils/polls';

interface CreatePollDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** Sends the poll; resolves to false when it could not be sent (the dialog stays open). */
	onCreate: (body: string, settings: PollSettings) => Promise<boolean>;
}

const emptyOptions = () => ['', ''];

/** The "Create poll" dialog: question, 2 to 10 options, multiple choice, anonymous, optional close time. */
export function CreatePollDialog({ open, onOpenChange, onCreate }: CreatePollDialogProps) {
	const { t } = useTranslation();
	const [question, setQuestion] = useState('');
	const [options, setOptions] = useState<string[]>(emptyOptions);
	const [multiple, setMultiple] = useState(false);
	const [anonymous, setAnonymous] = useState(false);
	const [closesAt, setClosesAt] = useState<Date | undefined>();
	const [error, setError] = useState<PollDraftError | null>(null);
	const [busy, setBusy] = useState(false);

	const reset = () => {
		setQuestion('');
		setOptions(emptyOptions());
		setMultiple(false);
		setAnonymous(false);
		setClosesAt(undefined);
		setError(null);
	};

	const submit = async () => {
		const built = buildPoll({ question, options, multiple, anonymous, closesAt });
		if (!built.ok) {
			setError(built.error);
			return;
		}
		setBusy(true);
		try {
			if (await onCreate(built.body, built.settings)) {
				reset();
				onOpenChange(false);
			} else {
				toast.error(t('poll.errors.failed'));
			}
		} finally {
			setBusy(false);
		}
	};

	const setOption = (i: number, value: string) => setOptions((list) => list.map((o, j) => (j === i ? value : o)));

	return (
		<ModalShell
			open={open}
			onOpenChange={onOpenChange}
			title={t('poll.create_title')}
			size="md"
			footer={
				<>
					<Button variant="ghost" onClick={() => onOpenChange(false)} disabled={busy}>
						{t('common.cancel')}
					</Button>
					<Button onClick={() => void submit()} disabled={busy}>
						{t('poll.send')}
					</Button>
				</>
			}
		>
			<div className="flex flex-col gap-4">
				<FormField label={t('poll.question')} required>
					{(c) => (
						<Input
							{...c}
							value={question}
							maxLength={MAX_QUESTION_LENGTH}
							placeholder={t('poll.question_placeholder')}
							onChange={(e) => setQuestion(e.target.value)}
							dir="auto"
						/>
					)}
				</FormField>

				<fieldset className="flex flex-col gap-2">
					<legend className="mb-1 text-sm font-medium text-foreground">{t('poll.options')}</legend>
					{options.map((o, i) => (
						<div key={i} className="flex items-center gap-2">
							<Input
								value={o}
								maxLength={MAX_OPTION_LENGTH}
								placeholder={t('poll.option_n', { n: i + 1 })}
								aria-label={t('poll.option_n', { n: i + 1 })}
								onChange={(e) => setOption(i, e.target.value)}
								dir="auto"
							/>
							<button
								type="button"
								className="cursor-pointer rounded-md p-1.5 text-muted-foreground hover:bg-muted hover:text-foreground disabled:cursor-not-allowed disabled:opacity-40"
								disabled={options.length <= MIN_POLL_OPTIONS}
								onClick={() => setOptions((list) => list.filter((_, j) => j !== i))}
								aria-label={t('poll.remove_option', { n: i + 1 })}
							>
								<IconClose size={16} />
							</button>
						</div>
					))}
					<Button
						variant="ghost"
						size="sm"
						className="self-start"
						disabled={options.length >= MAX_POLL_OPTIONS}
						onClick={() => setOptions((list) => [...list, ''])}
					>
						<IconPlus size={14} className="me-1" />
						{t('poll.add_option')}
					</Button>
				</fieldset>

				<label className="flex items-center justify-between gap-3 text-sm">
					<span>
						<span className="block font-medium text-foreground">{t('poll.multiple')}</span>
						<span className="block text-xs text-muted-foreground">{t('poll.multiple_hint')}</span>
					</span>
					<Switch checked={multiple} onCheckedChange={setMultiple} />
				</label>
				<label className="flex items-center justify-between gap-3 text-sm">
					<span>
						<span className="block font-medium text-foreground">{t('poll.anonymous')}</span>
						<span className="block text-xs text-muted-foreground">{t('poll.anonymous_hint')}</span>
					</span>
					<Switch checked={anonymous} onCheckedChange={setAnonymous} />
				</label>

				<FormField label={t('poll.closes_at')} hint={t('poll.closes_at_hint')}>
					{(c) => (
						<DateTimePicker {...c} value={closesAt} onChange={setClosesAt} minDate={new Date()} placeholder={t('poll.closes_placeholder')} />
					)}
				</FormField>

				{error && (
					<p role="alert" className="text-sm text-destructive">
						{t(`poll.draft_error.${error}`)}
					</p>
				)}
			</div>
		</ModalShell>
	);
}
