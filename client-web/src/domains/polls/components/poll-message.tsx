import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { format } from 'date-fns';
import { enUS, faIR, arSA, ru, tr } from 'date-fns/locale';
import { IconCheck, IconCheckbox, IconCircle, IconMoreVertical, IconPoll, IconSquare } from '@cove/icons';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { ConfirmModal } from '@/components/ConfirmModal';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { useAppIdle, useVisibleInterval } from '@/lib/page-activity';
import { cn } from '@/lib/utils';
import { useAuthStore } from '@/store/store';
import type { Channel, Message } from '@/types/api';
import { wsPollClose, wsPollVote } from '@/ws';
import {
	applyLocalVote,
	canClosePoll,
	isPollClosed,
	mapPollMessage,
	nextSelection,
	parsePoll,
	pollErrorKey,
	pollPercent,
	pollStateOf,
} from '../utils/polls';
import { PollVotesDialog } from './poll-votes-dialog';

const DATE_LOCALES = { en: enUS, fa: faIR, ar: arSA, ru, tr } as const;

interface PollMessageProps {
	msg: Message & { text?: string };
	channel: Channel;
}

/**
 * The body of a `poll` message: question, options with live percentage bars, vote count, and the poll's menu
 * (View votes for a named poll, Retract vote, Close poll for its creator or a channel admin). A tap on an option
 * votes (single choice replaces, multiple toggles); the bars move at once and the server's poll_update / poll_me
 * confirm. The bars stop animating while the app is hidden.
 */
export function PollMessage({ msg, channel }: PollMessageProps) {
	const { t, i18n } = useTranslation();
	const queryClient = useQueryClient();
	const myId = useAuthStore((s) => s.user?.id);
	const idle = useAppIdle();
	const body = parsePoll(msg.text);
	// A close time passing needs no event: re-evaluate it while the page is visible.
	const [now, setNow] = useState(() => new Date());
	useVisibleInterval(() => setNow(new Date()), msg.poll?.closes_at ? 15000 : null);
	const [votesOpen, setVotesOpen] = useState(false);
	const [confirmClose, setConfirmClose] = useState(false);

	const state = pollStateOf(msg);
	const closed = isPollClosed(msg, now);
	const settings = msg.poll;
	const sending = !!msg.pending;

	// The selection as of the last tap, so two quick taps (before the first one re-renders) build on each other
	// instead of the second one starting from the stale render.
	const mineRef = useRef(state.my_votes);
	useEffect(() => {
		mineRef.current = state.my_votes;
	}, [state.my_votes]);

	const vote = useCallback(
		(selection: number[]) => {
			if (!settings || closed || sending) return;
			mineRef.current = selection;
			queryClient.setQueryData(['messages', channel.id], (old: any) =>
				mapPollMessage(old, msg.id, (m) => applyLocalVote(m, myId, selection)),
			);
			if (!wsPollVote(channel.id, msg.id, selection)) {
				toast.error(t(pollErrorKey(undefined)));
				void queryClient.invalidateQueries({ queryKey: ['messages', channel.id] });
			}
		},
		[settings, closed, sending, queryClient, channel.id, msg.id, myId, t],
	);

	const names = channel.member_names;
	const voterLists = useMemo(() => state.voters, [state.voters]);

	if (!settings || !body) {
		return <span className="text-sm text-muted-foreground">{t('poll.unavailable')}</span>;
	}

	const dateLocale = DATE_LOCALES[(i18n.language?.slice(0, 2) as keyof typeof DATE_LOCALES) ?? 'en'] ?? enUS;
	const canClose = !closed && canClosePoll(msg, myId, channel.user_role);
	const canRetract = !closed && state.my_votes.length > 0;
	const canViewVotes = !settings.anonymous && !!voterLists && state.total_voters > 0;

	return (
		<div className="w-[min(100%,22rem)] min-w-[15rem] max-w-full py-1" dir="auto">
			<div className="flex items-start gap-2">
				<IconPoll size={18} className="mt-0.5 shrink-0 text-link" aria-hidden />
				<p className="min-w-0 flex-1 whitespace-pre-wrap break-words text-[15px] font-semibold leading-[22px] text-foreground">{body.q}</p>
				{(canViewVotes || canRetract || canClose) && (
					<DropdownMenu>
						<DropdownMenuTrigger asChild>
							<button
								type="button"
								className="cursor-pointer rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground focus:outline-none"
								aria-label={t('poll.menu')}
							>
								<IconMoreVertical size={16} />
							</button>
						</DropdownMenuTrigger>
						<DropdownMenuContent align="end" className="rounded-xl border-border bg-popover p-1">
							{canViewVotes && (
								<DropdownMenuItem className="cursor-pointer rounded-lg px-3 py-2 text-sm" onClick={() => setVotesOpen(true)}>
									{t('poll.view_votes')}
								</DropdownMenuItem>
							)}
							{canRetract && (
								<DropdownMenuItem className="cursor-pointer rounded-lg px-3 py-2 text-sm" onClick={() => vote([])}>
									{t('poll.retract')}
								</DropdownMenuItem>
							)}
							{canClose && (
								<DropdownMenuItem className="cursor-pointer rounded-lg px-3 py-2 text-sm text-destructive" onClick={() => setConfirmClose(true)}>
									{t('poll.close')}
								</DropdownMenuItem>
							)}
						</DropdownMenuContent>
					</DropdownMenu>
				)}
			</div>
			<p className="ms-[26px] mt-0.5 text-xs text-muted-foreground">
				{[
					settings.anonymous ? t('poll.anonymous_label') : t('poll.public_label'),
					settings.multiple ? t('poll.multiple_label') : t('poll.single_label'),
				].join(' · ')}
			</p>

			<ul className="mt-2 flex flex-col gap-1.5" role={settings.multiple ? 'group' : 'radiogroup'} aria-label={body.q}>
				{body.o.map((label, i) => {
					const count = state.counts[i] ?? 0;
					const pct = pollPercent(count, state.total_voters);
					const mine = state.my_votes.includes(i);
					const Icon = settings.multiple ? (mine ? IconCheckbox : IconSquare) : mine ? IconCheck : IconCircle;
					return (
						<li key={i}>
							<button
								type="button"
								disabled={closed || sending}
								role={settings.multiple ? 'checkbox' : 'radio'}
								aria-checked={mine}
								onClick={() => vote(nextSelection(mineRef.current, i, settings.multiple))}
								className={cn(
									'relative flex w-full items-center gap-2 overflow-hidden rounded-lg border px-2.5 py-2 text-start text-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-ring',
									mine ? 'border-primary/60' : 'border-border',
									closed || sending ? 'cursor-default' : 'cursor-pointer hover:bg-muted/50',
								)}
							>
								<span
									aria-hidden
									className={cn('absolute inset-y-0 start-0 bg-primary/15', idle ? '' : 'transition-[width] duration-500 ease-out')}
									style={{ width: `${pct}%` }}
								/>
								<Icon size={16} className={cn('relative shrink-0', mine ? 'text-link' : 'text-muted-foreground')} aria-hidden />
								<span className="relative min-w-0 flex-1 break-words" dir="auto">
									{label}
								</span>
								<span className="relative shrink-0 text-xs tabular-nums text-muted-foreground">
									{pct}% · {count}
								</span>
							</button>
						</li>
					);
				})}
			</ul>

			<p className="mt-2 text-xs text-muted-foreground" aria-live="polite">
				{t('poll.total_votes', { count: state.total_voters })}
				{closed
					? ` · ${t('poll.closed')}`
					: settings.closes_at
						? ` · ${t('poll.closes_on', { when: format(new Date(settings.closes_at), 'PPp', { locale: dateLocale }) })}`
						: ''}
			</p>

			{canViewVotes && voterLists && (
				<PollVotesDialog
					open={votesOpen}
					onOpenChange={setVotesOpen}
					options={body.o}
					counts={state.counts}
					voters={voterLists}
					names={names}
				/>
			)}
			<ConfirmModal
				isOpen={confirmClose}
				onClose={() => setConfirmClose(false)}
				onConfirm={() => wsPollClose(channel.id, msg.id)}
				title={t('poll.close_title')}
				message={t('poll.close_message')}
				confirmText={t('poll.close')}
				variant="danger"
			/>
		</div>
	);
}
