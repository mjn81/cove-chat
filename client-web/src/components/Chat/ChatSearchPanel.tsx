import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { CornerUpLeft, Loader2 } from 'lucide-react';

import { DatePicker } from '@/components/date-picker';
import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { useHistoryIndex } from '@/hooks/useHistoryIndex';
import { NO_FILTERS, filterIndexed, hasActiveFilters, type SearchFilters } from '@/lib/history-filter';
import type { HasKind } from '@/lib/history-index';
import type { Channel } from '@/types/api';

const HAS_KINDS: HasKind[] = ['link', 'file', 'media', 'voice'];
const PAGE = 100;
const NO_NAMES: Record<string, string> = {};
// Radix Select has no empty-string item value, so "anyone" gets a sentinel.
const ANY_SENDER = '__any__';

interface Props {
	channel: Channel;
	filters: SearchFilters;
	onFiltersChange: (next: SearchFilters) => void;
	onJump: (messageId: string) => void;
	/** Show the filter fields (sender, dates, has); the results list is shown whenever anything is set. */
	showFilters: boolean;
}

/**
 * In-chat search over the decrypted history held on this device: the text query from the top bar combined with a
 * sender, a date range and "has link / file / media / voice". Results are listed newest first; picking one scrolls
 * the chat to that message, even when it is older than what the chat has loaded.
 */
export function ChatSearchPanel({ channel, filters, onFiltersChange, onJump, showFilters }: Props) {
	const { t } = useTranslation();
	const history = useHistoryIndex(channel.id, true);
	const [limit, setLimit] = useState(PAGE);
	const active = hasActiveFilters(filters);

	const results = useMemo(() => (active ? filterIndexed(history.entries, filters) : []), [active, history.entries, filters]);
	const set = (patch: Partial<SearchFilters>) => {
		setLimit(PAGE);
		onFiltersChange({ ...filters, ...patch });
	};
	const names = channel.member_names ?? NO_NAMES;
	const senders = useMemo(
		() => [...new Set([...(channel.members ?? []), ...Object.keys(names)])].sort((a, b) => (names[a] ?? a).localeCompare(names[b] ?? b)),
		[channel.members, names],
	);

	return (
		<div className="absolute inset-0 z-30 flex min-h-0 flex-col bg-background" data-testid="chat-search-panel">
			{showFilters && (
				<div className="flex flex-col gap-3 border-b border-border p-3">
					<div className="grid grid-cols-[repeat(auto-fit,minmax(10.5rem,1fr))] gap-2">
						<label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
							{t('chat_search.sender')}
							<Select value={filters.senderId || ANY_SENDER} onValueChange={(v) => set({ senderId: v === ANY_SENDER ? '' : v })}>
								<SelectTrigger className="h-9 px-2" aria-label={t('chat_search.sender')} data-testid="chat-search-sender">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									<SelectItem value={ANY_SENDER}>{t('chat_search.any_sender')}</SelectItem>
									{senders.map((id) => (
										<SelectItem key={id} value={id}>
											{names[id] || id}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</label>
						<label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
							{t('chat_search.from')}
							<DatePicker value={filters.from} max={filters.to || undefined} onChange={(from) => set({ from })} aria-label={t('chat_search.from')} className="w-full" />
						</label>
						<label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
							{t('chat_search.to')}
							<DatePicker value={filters.to} min={filters.from || undefined} onChange={(to) => set({ to })} aria-label={t('chat_search.to')} className="w-full" />
						</label>
					</div>
					<div className="flex flex-wrap items-center gap-2" role="group" aria-label={t('chat_search.has')}>
						<span className="text-xs text-muted-foreground">{t('chat_search.has')}</span>
						{HAS_KINDS.map((k) => (
							<Button
								key={k}
								type="button"
								size="sm"
								aria-pressed={filters.has === k}
								variant={filters.has === k ? 'default' : 'secondary'}
								onClick={() => set({ has: filters.has === k ? '' : k })}
							>
								{t(`chat_search.has_${k}`)}
							</Button>
						))}
						{hasActiveFilters(filters) && (
							<Button type="button" size="sm" variant="ghost" onClick={() => onFiltersChange(NO_FILTERS)}>
								{t('chat_search.clear')}
							</Button>
						)}
					</div>
				</div>
			)}

			<div className="min-h-0 flex-1 overflow-y-auto p-3">
				{!active && <p className="text-sm text-muted-foreground">{t('chat_search.hint')}</p>}
				{active && (
					<p className="mb-2 flex items-center gap-2 text-xs text-muted-foreground" aria-live="polite">
						{t('chat_search.results', { count: results.length })}
						{history.scanning && <Loader2 className="h-3 w-3 animate-spin" aria-label={t('chat_search.scanning')} />}
					</p>
				)}
				{active && !history.scanning && results.length === 0 && (
					<p className="text-sm text-muted-foreground">{t('chat_search.no_results')}</p>
				)}
				{results.length > 0 && (
					<ul className="divide-y divide-border/60 overflow-hidden rounded-xl bg-background text-sm">
						{results.slice(0, limit).map((m) => (
							<li key={m.id}>
								<button
									type="button"
									onClick={() => onJump(m.id)}
									className="flex w-full min-w-0 flex-col gap-0.5 px-3 py-2 text-start hover:bg-accent"
								>
									<span className="flex items-center gap-1 text-xs text-muted-foreground">
										<span className="truncate font-medium text-foreground">{names[m.sender_id] || m.sender_id}</span>
										<span>{'·'}</span>
										<span className="shrink-0"><bdi dir="ltr">{new Date(m.sent_at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}</bdi></span>
										<CornerUpLeft size={12} className="ms-auto shrink-0 rtl:-scale-x-100" aria-hidden />
									</span>
									<span className="line-clamp-2 break-words text-foreground">
										{m.text.trim() || t(`chat_search.has_${m.kinds[0] ?? 'file'}`)}
									</span>
								</button>
							</li>
						))}
					</ul>
				)}
				{results.length > limit && (
					<Button type="button" variant="ghost" size="sm" className="mt-2" onClick={() => setLimit((n) => n + PAGE)}>
						{t('common.load_more')}
					</Button>
				)}
				{active && !history.scanning && !history.complete && !history.failed && (
					<Button type="button" variant="ghost" size="sm" className="mt-2" onClick={history.scanMore}>
						{t('chat_search.scan_older')}
					</Button>
				)}
			</div>
		</div>
	);
}
