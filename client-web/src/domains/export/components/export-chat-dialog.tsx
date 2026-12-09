import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconLoader, IconWarning } from '@cove/icons';

import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { DatePicker } from '@/components/date-picker';
import { FormField } from '@/components/form-field';
import { ModalShell } from '@/components/modal-shell';
import { SwitchRow } from '@/components/setting-row';
import { cn } from '@/lib/utils';
import { useAuthStore } from '@/store/auth.slice';
import { formatFileSize } from '@/utils/file';
import { getChannelDisplayName } from '@/utils/channel';
import type { Channel } from '@/types/api';
import type { ExportFormat, ExportProgress, ExportStats } from '../types/export.types';
import { exportChat, canExportChannel } from '../utils/export-chat';
import { ExportCancelledError, MAX_ATTACHMENT_BYTES } from '../utils/export-runner';
import { localDay } from '../utils/export-model';

interface ExportChatDialogProps {
	channel: Channel;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

type RunState =
	| { kind: 'idle' }
	| { kind: 'running'; progress: ExportProgress }
	| { kind: 'done'; stats: ExportStats; savedTo: string | null }
	| { kind: 'failed'; reason: 'key' | 'error' }
	| { kind: 'cancelled' };

const FORMATS: ExportFormat[] = ['html', 'json', 'markdown'];

/**
 * Options and progress of "Export chat": format, date range, attachments. The export runs here on the device
 * (messages are decrypted locally, the server never sees plaintext) and can be cancelled at any point.
 */
export function ExportChatDialog({ channel, open, onOpenChange }: ExportChatDialogProps) {
	const { t } = useTranslation();
	const user = useAuthStore((s) => s.user);
	const [format, setFormat] = useState<ExportFormat>('html');
	const [from, setFrom] = useState('');
	const [to, setTo] = useState('');
	const [attachments, setAttachments] = useState(false);
	const [state, setState] = useState<RunState>({ kind: 'idle' });
	const abortRef = useRef<AbortController | null>(null);
	const running = state.kind === 'running';
	const today = localDay(new Date());

	// Closing the dialog (or leaving the chat) cancels a running export.
	useEffect(() => () => abortRef.current?.abort(), []);

	const start = async () => {
		if (!user) return;
		if (!canExportChannel(channel.id)) {
			setState({ kind: 'failed', reason: 'key' });
			return;
		}
		const controller = new AbortController();
		abortRef.current = controller;
		setState({ kind: 'running', progress: { phase: 'messages', fraction: 0, messages: 0, attachments: 0, attachmentBytes: 0, omittedAttachments: 0 } });
		try {
			const { stats, savedTo } = await exportChat(
				channel,
				user.id,
				user.username,
				{ format, from, to, includeAttachments: attachments },
				controller.signal,
				(progress) => setState((s) => (s.kind === 'running' ? { kind: 'running', progress } : s)),
			);
			setState({ kind: 'done', stats, savedTo });
			toast.success(t('export.done'));
		} catch (err) {
			if (err instanceof ExportCancelledError || controller.signal.aborted) {
				setState({ kind: 'cancelled' });
			} else {
				setState({ kind: 'failed', reason: 'error' });
			}
		} finally {
			abortRef.current = null;
		}
	};

	const cancel = () => abortRef.current?.abort();

	const handleOpenChange = (next: boolean) => {
		if (!next) cancel();
		onOpenChange(next);
	};

	const progress = state.kind === 'running' ? state.progress : null;
	const name = getChannelDisplayName(channel, user?.id ?? '');

	return (
		<ModalShell
			open={open}
			onOpenChange={handleOpenChange}
			title={t('export.title')}
			description={t('export.description', { name })}
			size="md"
			footer={
				running ? (
					<Button type="button" variant="secondary" onClick={cancel} data-testid="export-cancel">
						{t('export.cancel')}
					</Button>
				) : (
					<>
						<Button type="button" variant="secondary" onClick={() => handleOpenChange(false)}>
							{t('common.close')}
						</Button>
						<Button type="button" onClick={start} disabled={Boolean(from && to && from > to)} data-testid="export-start">
							{state.kind === 'done' || state.kind === 'cancelled' || state.kind === 'failed' ? t('export.again') : t('export.start')}
						</Button>
					</>
				)
			}
		>
			<div className="flex flex-col gap-4">
				<FormField label={t('export.format')}>
					{() => (
						<div role="radiogroup" aria-label={t('export.format')} className="flex flex-wrap gap-2">
							{FORMATS.map((f) => (
								<Button
									key={f}
									type="button"
									size="sm"
									role="radio"
									aria-checked={format === f}
									disabled={running}
									variant={format === f ? 'default' : 'secondary'}
									onClick={() => setFormat(f)}
								>
									{t(`export.format_${f}`)}
								</Button>
							))}
						</div>
					)}
				</FormField>

				<FormField label={t('export.range')} hint={t('export.range_hint')}>
					{() => (
						<div className="grid grid-cols-2 gap-2">
							<DatePicker value={from} onChange={setFrom} max={to || today} placeholder={t('export.from')} aria-label={t('export.from')} disabled={running} />
							<DatePicker value={to} onChange={setTo} min={from || undefined} max={today} placeholder={t('export.to')} aria-label={t('export.to')} disabled={running} />
						</div>
					)}
				</FormField>

				<div className="flex flex-col gap-1">
					<SwitchRow
						title={t('export.attachments')}
						description={t('export.attachments_hint')}
						checked={attachments}
						onCheckedChange={setAttachments}
						disabled={running}
					/>
					{attachments && (
						<p className="flex items-start gap-2 rounded-lg border border-warning/40 bg-warning/10 p-3 text-xs text-foreground" role="note" data-testid="export-size-warning">
							<IconWarning size={14} className="mt-0.5 shrink-0 text-warning" />
							<span>{t('export.size_warning', { size: formatFileSize(MAX_ATTACHMENT_BYTES) })}</span>
						</p>
					)}
				</div>

				{progress && (
					<div className="flex flex-col gap-2" role="status" aria-live="polite" data-testid="export-progress">
						<Progress value={Math.round(progress.fraction * 100)} aria-label={t('export.progress_label')} />
						<p className="flex items-center gap-2 text-sm text-muted-foreground">
							<IconLoader size={14} className="animate-spin" />
							<span>
								{progress.phase === 'writing'
									? t('export.progress_writing')
									: progress.phase === 'attachments'
										? t('export.progress_attachments', { count: progress.attachments, size: formatFileSize(progress.attachmentBytes) })
										: t('export.progress_messages', { count: progress.messages })}
							</span>
						</p>
					</div>
				)}

				{state.kind === 'done' && (
					<div className="flex flex-col gap-1 text-sm" role="status" data-testid="export-result">
						<p className="font-medium text-foreground">{t('export.done')}</p>
						<p className="text-muted-foreground">{t('export.done_stats', { messages: state.stats.messages, files: state.stats.attachments })}</p>
						{state.savedTo && <p className={cn('break-all text-muted-foreground')} dir="ltr">{t('export.saved_to', { path: state.savedTo })}</p>}
						{state.stats.omittedAttachments > 0 && <p className="text-warning">{t('export.done_omitted', { count: state.stats.omittedAttachments })}</p>}
					</div>
				)}
				{state.kind === 'cancelled' && <p className="text-sm text-muted-foreground" role="status">{t('export.cancelled')}</p>}
				{state.kind === 'failed' && (
					<p className="text-sm text-destructive" role="alert">
						{state.reason === 'key' ? t('export.no_key') : t('export.failed')}
					</p>
				)}
			</div>
		</ModalShell>
	);
}
