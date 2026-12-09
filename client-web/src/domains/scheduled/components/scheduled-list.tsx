import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCalendarClock, IconEdit, IconSend, IconTrash } from '@cove/icons';

import { ConfirmModal } from '@/components/ConfirmModal';
import { ModalShell } from '@/components/modal-shell';
import { Button } from '@/components/ui/button';
import { formatMediumDateTime } from '@/lib/calendar';
import { decryptScheduled, useChannelScheduled, useScheduledActions } from '../hooks/use-scheduled';
import type { ScheduledItem } from '../utils/scheduled';
import { ScheduleDialog } from './schedule-dialog';

interface ScheduledListProps {
	channelId: string;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

/** Decrypted text of each pending item (null: it could not be decrypted), keyed by `id:nonce` so an edit refreshes it. */
function useDecrypted(items: ScheduledItem[]) {
	const [texts, setTexts] = useState<Record<string, string | null>>({});
	useEffect(() => {
		let cancelled = false;
		for (const item of items) {
			const key = `${item.id}:${item.nonce}`;
			if (key in texts) continue;
			void decryptScheduled(item).then((text) => {
				if (!cancelled) setTexts((prev) => ({ ...prev, [key]: text }));
			});
		}
		return () => {
			cancelled = true;
		};
		// eslint-disable-next-line react-hooks/exhaustive-deps -- only new items need work
	}, [items]);
	return (item: ScheduledItem): string | null | undefined => texts[`${item.id}:${item.nonce}`];
}

/** The pending scheduled messages of a chat, soonest first, with edit, send now and delete. */
export function ScheduledList({ channelId, open, onOpenChange }: ScheduledListProps) {
	const { t, i18n } = useTranslation();
	const items = useChannelScheduled(channelId);
	const textOf = useDecrypted(items);
	const actions = useScheduledActions();
	const [editing, setEditing] = useState<ScheduledItem | null>(null);
	const [sending, setSending] = useState<ScheduledItem | null>(null);
	const [deleting, setDeleting] = useState<ScheduledItem | null>(null);

	// The last item went away (sent, dropped, deleted here or on another device): nothing left to show.
	useEffect(() => {
		if (open && items.length === 0) onOpenChange(false);
	}, [open, items.length, onOpenChange]);

	const editingText = editing ? textOf(editing) : undefined;

	return (
		<>
			<ModalShell
				open={open}
				onOpenChange={onOpenChange}
				title={t('scheduled.title')}
				description={t('scheduled.count', { count: items.length })}
				size="md"
				bodyClassName="px-0 py-0"
			>
				{items.length === 0 ? (
					<div className="flex flex-col items-center gap-2 px-6 py-10 text-center text-muted-foreground">
						<IconCalendarClock className="size-8" aria-hidden="true" />
						<p className="text-sm font-medium text-foreground">{t('scheduled.empty')}</p>
						<p className="text-sm">{t('scheduled.empty_hint')}</p>
					</div>
				) : (
					<ul className="divide-y divide-border">
						{items.map((item) => {
							const text = textOf(item);
							return (
								<li key={item.id} className="flex items-start gap-2 px-4 py-3">
									<div className="min-w-0 flex-1">
										<p className="flex items-center gap-1.5 text-xs text-muted-foreground">
											<IconCalendarClock className="size-3.5 shrink-0" aria-hidden="true" />
											<span>{t('scheduled.sends', { time: formatMediumDateTime(i18n.language, new Date(item.send_at)) })}</span>
										</p>
										<p
											dir="auto"
											className={
												text === null
													? 'mt-1 text-sm italic text-muted-foreground'
													: 'mt-1 line-clamp-4 whitespace-pre-wrap break-words text-sm text-foreground'
											}
										>
											{text === null ? t('scheduled.undecryptable') : (text ?? '…')}
										</p>
									</div>
									<div className="flex shrink-0 items-center">
										<Button
											type="button"
											size="icon"
											variant="ghost"
											title={t('scheduled.edit')}
											aria-label={t('scheduled.edit')}
											disabled={text == null}
											onClick={() => setEditing(item)}
										>
											<IconEdit />
										</Button>
										<Button
											type="button"
											size="icon"
											variant="ghost"
											title={t('scheduled.send_now')}
											aria-label={t('scheduled.send_now')}
											onClick={() => setSending(item)}
										>
											<IconSend className="rtl:-scale-x-100" />
										</Button>
										<Button
											type="button"
											size="icon"
											variant="ghost"
											className="text-destructive hover:text-destructive"
											title={t('scheduled.delete')}
											aria-label={t('scheduled.delete')}
											onClick={() => setDeleting(item)}
										>
											<IconTrash />
										</Button>
									</div>
								</li>
							);
						})}
					</ul>
				)}
			</ModalShell>

			{editing && editingText != null && (
				<ScheduleDialog
					open
					mode="edit"
					editableText
					text={editingText}
					initialAt={new Date(editing.send_at)}
					onOpenChange={(o) => !o && setEditing(null)}
					onConfirm={(at, text) => {
						const item = editing;
						return actions.edit(item, {
							text: text === editingText ? null : text,
							sendAt: at.getTime() === Date.parse(item.send_at) ? null : at,
						});
					}}
				/>
			)}

			<ConfirmModal
				isOpen={!!sending}
				onClose={() => setSending(null)}
				onConfirm={() => sending && void actions.sendNow(sending)}
				title={t('scheduled.confirm_send_title')}
				message={t('scheduled.confirm_send_body')}
				confirmText={t('scheduled.send_now')}
			/>
			<ConfirmModal
				isOpen={!!deleting}
				onClose={() => setDeleting(null)}
				onConfirm={() => deleting && void actions.remove(deleting)}
				title={t('scheduled.confirm_delete_title')}
				message={t('scheduled.confirm_delete_body')}
				confirmText={t('scheduled.delete')}
				variant="danger"
			/>
		</>
	);
}
