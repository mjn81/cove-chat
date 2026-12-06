import { useTranslation } from 'react-i18next';

import { ModalShell } from '@/components/modal-shell';

interface PollVotesDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	options: string[];
	counts: number[];
	/** Per option, the voter ids the server listed (capped; the counts are complete). */
	voters: string[][];
	names: Record<string, string> | undefined;
}

/** "View votes" of a non-anonymous poll: for every option, who voted for it. */
export function PollVotesDialog({ open, onOpenChange, options, counts, voters, names }: PollVotesDialogProps) {
	const { t } = useTranslation();
	return (
		<ModalShell open={open} onOpenChange={onOpenChange} title={t('poll.votes_title')} size="md">
			<div className="flex flex-col gap-4">
				{options.map((label, i) => {
					const list = voters[i] ?? [];
					const more = Math.max(0, (counts[i] ?? 0) - list.length);
					return (
						<section key={i}>
							<h3 className="flex items-baseline justify-between gap-2 text-sm font-semibold text-foreground" dir="auto">
								<span className="min-w-0 break-words">{label}</span>
								<span className="shrink-0 text-xs font-normal text-muted-foreground">{t('poll.vote_count', { count: counts[i] ?? 0 })}</span>
							</h3>
							{list.length === 0 && more === 0 ? (
								<p className="mt-1 text-xs text-muted-foreground">{t('poll.no_voters')}</p>
							) : (
								<ul className="mt-1 flex flex-col gap-0.5 text-sm text-foreground/90">
									{list.map((id) => (
										<li key={id} dir="auto">
											{names?.[id] ?? t('chat.someone')}
										</li>
									))}
									{more > 0 && <li className="text-xs text-muted-foreground">{t('poll.and_more', { count: more })}</li>}
								</ul>
							)}
						</section>
					);
				})}
			</div>
		</ModalShell>
	);
}
