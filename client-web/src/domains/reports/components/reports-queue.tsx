import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCheck, IconClose, IconCornerUpRight, IconFlag, IconLoader, IconMessageWarning, IconTrash, IconUserMinus } from '@cove/icons';

import { apiLeaveChannel } from '@/api/client';
import { ConfirmModal } from '@/components/ConfirmModal';
import { ModalShell } from '@/components/modal-shell';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { formatMediumDateTime } from '@/lib/calendar';
import { cn } from '@/lib/utils';
import { useChannelStore } from '@/store/store';
import { toast } from 'sonner';
import { useCloseReport, useReportQueue } from '../hooks/use-reports';
import { useReportJump } from '../store/report-jump.store';
import { actionLabelKey, availableActions, type ReportItem, type ReportStatusFilter } from '../utils/reports';

interface ReportsQueueProps {
	/** One channel's queue; absent for the whole server's. */
	channelId?: string;
	/** Called after the moderator asked to see a message (the surrounding dialog closes so the chat is visible). */
	onJumped?: () => void;
}

type Pending = { kind: 'delete' | 'kick'; report: ReportItem } | { kind: 'warn'; report: ReportItem } | null;

/**
 * The moderation queue: open and closed reports with who reported what, the text the reporter shared, and the actions
 * (dismiss, delete the message, warn, remove from the channel, mark resolved, jump to the message). Used by the
 * server admin panel and the channel's reports dialog; the server decides who may see and do what.
 */
export function ReportsQueue({ channelId, onJumped }: ReportsQueueProps) {
	const { t, i18n } = useTranslation();
	const [status, setStatus] = useState<ReportStatusFilter>('open');
	const queue = useReportQueue(channelId, status);
	const close = useCloseReport();
	const channels = useChannelStore((s) => s.channels);
	const [pending, setPending] = useState<Pending>(null);
	const [warnNote, setWarnNote] = useState('');

	const items = queue.data?.pages.flatMap((p) => p.items) ?? [];
	const openCount = queue.data?.pages[0]?.open_count ?? 0;

	const channelOf = (r: ReportItem) => channels.find((c) => c.id === r.channel_id);
	// Removing someone uses the channel's own member endpoint, so it needs the moderator to be an admin there above the target.
	const canKick = (r: ReportItem) => {
		const ch = channelOf(r);
		if (!ch || (ch.user_role ?? 0) < 10) return false;
		return (ch.member_roles?.[r.target.id] ?? 0) < ch.user_role && !ch.member_remote?.[r.target.id] && ch.members?.includes(r.target.id);
	};

	const act = (r: ReportItem, action: 'dismiss' | 'resolve') => close.mutate({ id: r.id, action });

	const jump = (r: ReportItem) => {
		const ch = channelOf(r);
		if (!ch || !r.message_id) return;
		useChannelStore.getState().setActiveChannel(ch);
		useReportJump.getState().jump(ch.id, r.message_id);
		window.dispatchEvent(new Event('cove:close-overlays'));
		onJumped?.();
	};

	const confirm = async () => {
		const p = pending;
		if (!p) return;
		if (p.kind === 'kick') {
			try {
				await apiLeaveChannel(p.report.channel_id as string, p.report.target.id);
			} catch {
				toast.error(t('apiErrors.report_failed'));
				return;
			}
			close.mutate({ id: p.report.id, action: 'resolve' });
		} else if (p.kind === 'delete') {
			close.mutate({ id: p.report.id, action: 'delete_message' });
		} else {
			close.mutate({ id: p.report.id, action: 'warn', note: warnNote.trim() || undefined });
		}
		setPending(null);
		setWarnNote('');
	};

	return (
		<div className="space-y-4" data-testid="reports-queue">
			<div className="flex items-center gap-2">
				{(['open', 'closed'] as const).map((s) => (
					<Button
						key={s}
						type="button"
						size="sm"
						variant={status === s ? 'secondary' : 'ghost'}
						aria-pressed={status === s}
						onClick={() => setStatus(s)}
					>
						{t(`reports.queue.${s}`)}
						{s === 'open' && openCount > 0 && <Badge className="ms-2">{openCount}</Badge>}
					</Button>
				))}
			</div>

			{queue.isLoading && (
				<div className="flex justify-center py-8 text-muted-foreground">
					<IconLoader className="animate-spin" size={20} />
				</div>
			)}
			{!queue.isLoading && items.length === 0 && (
				<div className="flex flex-col items-center gap-2 py-10 text-center text-muted-foreground">
					<IconFlag size={28} aria-hidden="true" />
					<p className="text-sm">{t(status === 'open' ? 'reports.queue.empty_open' : 'reports.queue.empty_closed')}</p>
				</div>
			)}

			<ul className="space-y-3">
				{items.map((r) => {
					const can = availableActions(r, canKick(r));
					const ch = channelOf(r);
					return (
						<li key={r.id} className="space-y-3 rounded-xl bg-accent/40 p-4" data-testid="report-item">
							<div className="flex flex-wrap items-center gap-2">
								<Badge variant="secondary">{t(`reports.reasons.${r.reason}`)}</Badge>
								<span className="text-sm font-medium text-foreground">
									{r.kind === 'message' ? t('reports.queue.about_message', { name: r.target.username }) : t('reports.queue.about_user', { name: r.target.username })}
								</span>
								{r.channel_name && <span className="text-xs text-muted-foreground">{t('reports.queue.in_channel', { name: r.channel_name })}</span>}
								<span className="ms-auto text-xs text-muted-foreground">{formatMediumDateTime(i18n.language, new Date(r.created_at))}</span>
							</div>
							<p className="text-xs text-muted-foreground">{t('reports.queue.reported_by', { name: r.reporter.username })}</p>
							{r.note && <p className="whitespace-pre-wrap break-words rounded-md bg-muted p-2 text-sm text-foreground">{r.note}</p>}

							{r.kind === 'message' && r.status === 'open' && (
								<div className="space-y-1.5">
									{r.evidence?.message ? (
										<>
											<p className="text-xs font-medium text-foreground">{t('reports.queue.shared_text')}</p>
											<div className="space-y-1 rounded-md border border-border p-2 text-sm">
												{r.evidence.context?.map((c, i) => (
													<p key={c.message_id ?? i} className="whitespace-pre-wrap break-words text-muted-foreground">
														{c.text}
													</p>
												))}
												<p className="whitespace-pre-wrap break-words rounded bg-destructive/10 p-1.5 text-foreground">{r.evidence.message.text}</p>
											</div>
											<p className="text-[11px] text-muted-foreground">{t('reports.queue.shared_text_hint')}</p>
										</>
									) : (
										<p className="text-xs text-muted-foreground">{t('reports.queue.no_text')}</p>
									)}
								</div>
							)}

							{r.status === 'open' ? (
								<div className="flex flex-wrap gap-2">
									{can.jump && ch && (
										<Button type="button" size="sm" variant="outline" onClick={() => jump(r)}>
											<IconCornerUpRight size={14} className="rtl:-scale-x-100" />
											{t('reports.queue.jump')}
										</Button>
									)}
									{can.deleteMessage && (
										<Button type="button" size="sm" variant="outline" onClick={() => setPending({ kind: 'delete', report: r })} disabled={close.isPending}>
											<IconTrash size={14} />
											{t('reports.queue.delete_message')}
										</Button>
									)}
									{can.warn && (
										<Button type="button" size="sm" variant="outline" onClick={() => setPending({ kind: 'warn', report: r })} disabled={close.isPending}>
											<IconMessageWarning size={14} />
											{t('reports.queue.warn')}
										</Button>
									)}
									{can.kick && (
										<Button type="button" size="sm" variant="outline" onClick={() => setPending({ kind: 'kick', report: r })} disabled={close.isPending}>
											<IconUserMinus size={14} />
											{t('reports.queue.kick')}
										</Button>
									)}
									<Button type="button" size="sm" variant="ghost" onClick={() => act(r, 'dismiss')} disabled={close.isPending}>
										<IconClose size={14} />
										{t('reports.queue.dismiss')}
									</Button>
									<Button type="button" size="sm" onClick={() => act(r, 'resolve')} disabled={close.isPending}>
										<IconCheck size={14} />
										{t('reports.queue.resolve')}
									</Button>
								</div>
							) : (
								<p className={cn('text-xs text-muted-foreground')}>
									{t('reports.queue.handled', {
										action: t(actionLabelKey(r.action)),
										name: r.resolved_by?.username ?? '',
										time: r.resolved_at ? formatMediumDateTime(i18n.language, new Date(r.resolved_at)) : '',
									})}
								</p>
							)}
						</li>
					);
				})}
			</ul>

			{queue.hasNextPage && (
				<div className="flex justify-center">
					<Button type="button" variant="ghost" size="sm" onClick={() => void queue.fetchNextPage()} disabled={queue.isFetchingNextPage}>
						{t('reports.queue.more')}
					</Button>
				</div>
			)}

			<ConfirmModal
				isOpen={pending?.kind === 'delete'}
				onClose={() => setPending(null)}
				onConfirm={() => void confirm()}
				title={t('reports.queue.delete_confirm_title')}
				message={t('reports.queue.delete_confirm_body')}
				confirmText={t('reports.queue.delete_message')}
				variant="danger"
			/>
			<ConfirmModal
				isOpen={pending?.kind === 'kick'}
				onClose={() => setPending(null)}
				onConfirm={() => void confirm()}
				title={t('reports.queue.kick_confirm_title', { name: pending?.report.target.username ?? '' })}
				message={t('reports.queue.kick_confirm_body')}
				confirmText={t('reports.queue.kick')}
				variant="danger"
			/>
			{pending?.kind === 'warn' && (
				<ModalShell
					open
					onOpenChange={(o) => !o && setPending(null)}
					title={t('reports.queue.warn_title', { name: pending.report.target.username })}
					description={t('reports.queue.warn_body')}
					size="sm"
					footer={
						<>
							<Button type="button" variant="ghost" onClick={() => setPending(null)}>
								{t('common.cancel')}
							</Button>
							<Button type="button" onClick={() => void confirm()}>
								{t('reports.queue.warn_send')}
							</Button>
						</>
					}
				>
					<Textarea
						value={warnNote}
						maxLength={300}
						onChange={(e) => setWarnNote(e.target.value)}
						placeholder={t('reports.queue.warn_placeholder')}
						rows={3}
					/>
				</ModalShell>
			)}
		</div>
	);
}
