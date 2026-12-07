import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { ListFilter } from 'lucide-react';

import { DatePicker } from '@/components/date-picker';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { NO_FILTERS, activeFilterCount, type SearchFilters } from '@/lib/history-filter';
import type { HasKind } from '@/lib/history-index';
import { cn } from '@/lib/utils';
import type { Channel } from '@/types/api';

const HAS_KINDS: HasKind[] = ['link', 'file', 'media', 'voice'];
const NO_NAMES: Record<string, string> = {};
// Radix Select has no empty-string item value, so "anyone" gets a sentinel.
const ANY_SENDER = '__any__';

interface Props {
	channel: Channel;
	filters: SearchFilters;
	onFiltersChange: (next: SearchFilters) => void;
}

/**
 * The one small filter button of the in-chat search. It opens a popover with the sender, a date range and the kind of
 * media; nothing of it is visible until it is opened, except a count on the button when filters are set.
 */
export function ChatSearchFilters({ channel, filters, onFiltersChange }: Props) {
	const { t } = useTranslation();
	const count = activeFilterCount(filters);
	const set = (patch: Partial<SearchFilters>) => onFiltersChange({ ...filters, ...patch });
	const names = channel.member_names ?? NO_NAMES;
	const senders = useMemo(
		() => [...new Set([...(channel.members ?? []), ...Object.keys(names)])].sort((a, b) => (names[a] ?? a).localeCompare(names[b] ?? b)),
		[channel.members, names],
	);

	return (
		<Popover>
			<PopoverTrigger asChild>
				<button
					type="button"
					aria-label={t('chat_search.filters')}
					title={t('chat_search.filters')}
					data-testid="chat-search-filters-button"
					// Keeps the focus where it is, so opening the popover does not blur the search field.
					onMouseDown={(e) => e.preventDefault()}
					className={cn(
						'relative flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/60 data-[state=open]:bg-accent data-[state=open]:text-foreground',
						count > 0 && 'text-primary',
					)}
				>
					<ListFilter className="h-4 w-4" aria-hidden />
					{count > 0 && (
						<span className="absolute end-0.5 top-0.5 flex h-3.5 min-w-3.5 items-center justify-center rounded-full bg-primary px-0.5 text-[9px] font-bold leading-none text-primary-foreground">
							{count}
						</span>
					)}
				</button>
			</PopoverTrigger>
			<PopoverContent align="end" onOpenAutoFocus={(e) => e.preventDefault()} className="flex w-[min(20rem,calc(100vw-1.5rem))] flex-col gap-3 rounded-xl p-3" data-testid="chat-search-filters">
				<label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
					{t('chat_search.sender')}
					<Select value={filters.senderId || ANY_SENDER} onValueChange={(v) => set({ senderId: v === ANY_SENDER ? '' : v })}>
						<SelectTrigger className="h-9 px-2.5 text-sm" aria-label={t('chat_search.sender')} data-testid="chat-search-sender">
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
				<div className="grid grid-cols-2 gap-2">
					<label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
						{t('chat_search.from')}
						<DatePicker value={filters.from} max={filters.to || undefined} onChange={(from) => set({ from })} aria-label={t('chat_search.from')} className="w-full" />
					</label>
					<label className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
						{t('chat_search.to')}
						<DatePicker value={filters.to} min={filters.from || undefined} onChange={(to) => set({ to })} aria-label={t('chat_search.to')} className="w-full" />
					</label>
				</div>
				<div className="flex flex-col gap-1.5" role="group" aria-label={t('chat_search.has')}>
					<span className="text-xs text-muted-foreground">{t('chat_search.has')}</span>
					<div className="flex flex-wrap gap-1.5">
						{HAS_KINDS.map((k) => (
							<button
								key={k}
								type="button"
								aria-pressed={filters.has === k}
								onClick={() => set({ has: filters.has === k ? '' : k })}
								className={cn(
									'h-7 cursor-pointer rounded-full px-3 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/60',
									filters.has === k ? 'bg-primary text-primary-foreground' : 'bg-secondary text-foreground hover:bg-accent',
								)}
							>
								{t(`chat_search.has_${k}`)}
							</button>
						))}
					</div>
				</div>
				{count > 0 && (
					<button
						type="button"
						onClick={() => onFiltersChange({ ...NO_FILTERS, query: filters.query })}
						className="cursor-pointer self-start rounded-md px-1 text-xs font-medium text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/60"
					>
						{t('chat_search.clear')}
					</button>
				)}
			</PopoverContent>
		</Popover>
	);
}
