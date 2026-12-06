import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { APIError, apiCreateReport } from '@/api/client';
import { ModalShell } from '@/components/modal-shell';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { otherServers } from '@/domains/federation/utils/federation';
import type { Channel, Message } from '@/types/api';
import { buildEvidence, MAX_NOTE_LENGTH, REPORT_REASONS, reportErrorKey, type ReportReason } from '../utils/reports';

export type ReportTarget =
	| { kind: 'message'; channel: Channel; message: Message; messages: (Message & { text?: string })[] }
	| { kind: 'user'; userId: string; channel?: Channel };

interface ReportDialogProps {
	target: ReportTarget;
	onOpenChange: (open: boolean) => void;
}

/**
 * Reports a message or a user to the moderators. For a message the reporter can share the text their app decrypted
 * (the server cannot read it): the box is ticked by default and says exactly what is sent, where it is kept and
 * when it is deleted.
 */
export function ReportDialog({ target, onOpenChange }: ReportDialogProps) {
	const { t } = useTranslation();
	const [reason, setReason] = useState<ReportReason>('spam');
	const [note, setNote] = useState('');
	const [share, setShare] = useState(true);
	const [busy, setBusy] = useState(false);
	const isMessage = target.kind === 'message';
	const channel = target.channel;
	const shared = !!channel && otherServers(channel).length > 0;

	const submit = async () => {
		setBusy(true);
		try {
			const evidence = target.kind === 'message' && share ? buildEvidence(target.messages, target.message.id) : undefined;
			await apiCreateReport(
				target.kind === 'message'
					? { kind: 'message', channel_id: target.channel.id, message_id: target.message.id, reason, note: note.trim() || undefined, evidence }
					: { kind: 'user', user_id: target.userId, channel_id: target.channel?.id, reason, note: note.trim() || undefined },
			);
			toast.success(t('reports.sent'));
			onOpenChange(false);
		} catch (err) {
			const code = err instanceof APIError ? err.code : undefined;
			toast.error(t(reportErrorKey(code)));
			// Reporting the same thing twice cannot succeed: nothing more to do in the dialog.
			if (code === 'report_duplicate') onOpenChange(false);
		} finally {
			setBusy(false);
		}
	};

	return (
		<ModalShell
			open
			onOpenChange={(o) => !busy && onOpenChange(o)}
			title={isMessage ? t('reports.dialog_message_title') : t('reports.dialog_user_title')}
			description={t('reports.dialog_hint')}
			size="sm"
			footer={
				<>
					<Button type="button" variant="ghost" onClick={() => onOpenChange(false)} disabled={busy}>
						{t('common.cancel')}
					</Button>
					<Button type="button" variant="destructive" onClick={submit} disabled={busy} data-testid="report-submit">
						{t('reports.submit')}
					</Button>
				</>
			}
		>
			<div className="space-y-4">
				<fieldset className="space-y-1.5">
					<legend className="mb-1 text-sm font-medium text-foreground">{t('reports.reason')}</legend>
					{REPORT_REASONS.map((r) => (
						<label key={r} className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm text-foreground hover:bg-accent">
							<input
								type="radio"
								name="report-reason"
								value={r}
								checked={reason === r}
								onChange={() => setReason(r)}
								className="h-4 w-4 accent-primary"
							/>
							{t(`reports.reasons.${r}`)}
						</label>
					))}
				</fieldset>
				<div className="space-y-1.5">
					<Label htmlFor="report-note">{t('reports.note')}</Label>
					<Textarea
						id="report-note"
						value={note}
						maxLength={MAX_NOTE_LENGTH}
						onChange={(e) => setNote(e.target.value)}
						placeholder={t('reports.note_placeholder')}
						rows={3}
					/>
				</div>
				{isMessage && (
					<div className="flex items-start gap-2 rounded-md border border-border bg-muted p-3">
						<Checkbox id="report-share" checked={share} onCheckedChange={(v) => setShare(v === true)} className="mt-0.5" />
						<div className="space-y-1">
							<Label htmlFor="report-share" className="cursor-pointer">
								{t('reports.include_text')}
							</Label>
							<p className="text-xs text-muted-foreground">{t('reports.include_text_hint')}</p>
						</div>
					</div>
				)}
				{shared && <p className="text-xs text-muted-foreground">{t('reports.local_only')}</p>}
			</div>
		</ModalShell>
	);
}
