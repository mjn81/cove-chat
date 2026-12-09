import { useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useInfiniteQuery } from '@tanstack/react-query';
import { type CoveIcon, IconArchive, IconFile, IconFileAudio, IconFileImage, IconFileSpreadsheet, IconFileText, IconFileVideo, IconLoader, IconPlay, IconSearch } from '@cove/icons';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { EmptyState } from '@/components/empty-state';
import { NoFilesDoodle } from '@/components/doodles';
import { GroupedSection } from '@/components/grouped-list';
import { ModalShell } from '@/components/modal-shell';
import { SegmentedTabs } from '@/components/segmented-tabs';
import { apiChannelFiles } from '@/api/client';
import { cn } from '@/lib/utils';
import { formatLocale } from '@/utils/locale';
import { useHistoryIndex } from '@/hooks/useHistoryIndex';
import { filterLinkRows, linkRows } from '@/lib/history-filter';
import { domainOf } from '@/lib/link-extract';
import { ChannelLinksList } from './ChannelLinksList';
import { FileBubble } from '../FileBubble';
import {
	describeEntry,
	fileKind,
	filterByName,
	formatDuration,
	formatFileSize,
	groupByMonth,
	monthLabel,
	type FileItem,
	type FileKind,
} from './channel-files';

export type SharedFilter = 'media' | 'files' | 'links' | 'gifs';

// The server files an upload under the type it sniffs from the bytes, and an end-to-end encrypted upload sniffs as
// opaque data, so its `kind` filter cannot tell a photo from a document. Every tab therefore reads the same unfiltered
// list and sorts it on this device by the type in the decrypted message (the query is shared, so switching tabs is free).

const ALL_FILTERS: SharedFilter[] = ['media', 'files', 'links', 'gifs'];

/** A file entry shown as a grid tile (picture or video) rather than as a row. */
const isVisual = (i: FileItem) => i.mime.startsWith('image/') || i.mime.startsWith('video/');

const KIND_ICON: Record<FileKind, CoveIcon> = {
	pdf: IconFileText,
	doc: IconFileText,
	text: IconFileText,
	sheet: IconFileSpreadsheet,
	archive: IconArchive,
	audio: IconFileAudio,
	video: IconFileVideo,
	image: IconFileImage,
	other: IconFile,
};

/** Files, voice and video messages of a chat: a segmented control, a square media grid and grouped file rows by month. */
export function ChannelFilesTab({
	channelId,
	memberNames,
	onJumpToMessage,
	filters = ALL_FILTERS,
	className,
}: {
	channelId: string;
	/** User id to display name, for the sender shown on a link. */
	memberNames?: Record<string, string>;
	/** Scrolls the chat to a message (the Links tab offers it on every link). */
	onJumpToMessage?: (messageId: string) => void;
	/** Which tabs to offer, in order. */
	filters?: SharedFilter[];
	className?: string;
}) {
	const { t } = useTranslation();
	const [filter, setFilter] = useState<SharedFilter>(filters[0] ?? 'media');
	const [query, setQuery] = useState('');
	const [items, setItems] = useState<FileItem[]>([]);
	const [open, setOpen] = useState<FileItem | null>(null);
	const locale = formatLocale();

	const files = useInfiniteQuery({
		queryKey: ['channel-files', channelId, 'all'],
		queryFn: ({ pageParam }) => apiChannelFiles(channelId, undefined, pageParam),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (last) => last.next_cursor || undefined,
		enabled: filter !== 'links',
	});

	// The Links tab: the decrypted history of the chat, scanned on this device (see lib/history-index.ts).
	const history = useHistoryIndex(channelId, filter === 'links');
	const links = useMemo(
		() => filterLinkRows(linkRows(history.entries, domainOf), query),
		[history.entries, query],
	);

	const entries = useMemo(() => files.data?.pages.flatMap((p) => p.items ?? []) ?? [], [files.data]);

	// Names, captions and thumbnails live inside the encrypted messages: decrypt on the client, as the chat does.
	useEffect(() => {
		let live = true;
		void Promise.all(entries.map((e) => describeEntry(e, true))).then((d) => live && setItems(d));
		return () => {
			live = false;
		};
	}, [entries]);

	const shown = useMemo(() => {
		const named = filterByName(items, query);
		if (filter === 'gifs') return named.filter((i) => i.animated);
		if (filter === 'media') return named.filter((i) => !i.animated);
		return named;
	}, [items, query, filter]);
	const grid = useMemo(() => (filter === 'media' || filter === 'gifs' ? shown.filter(isVisual) : []), [shown, filter]);
	const list = useMemo(() => (filter === 'files' ? shown.filter((i) => !isVisual(i)) : []), [shown, filter]);
	const visible = grid.length + list.length;

	// Files are filtered on this device: keep reading pages while the tab would otherwise look empty.
	const { hasNextPage, isFetchingNextPage, fetchNextPage } = files;
	useEffect(() => {
		if (filter === 'links' || !hasNextPage || isFetchingNextPage) return;
		if (items.length === entries.length && visible < 12) void fetchNextPage();
	}, [filter, hasNextPage, isFetchingNextPage, fetchNextPage, items.length, entries.length, visible]);

	const sentAt = (i: FileItem) => i.entry.message_sent_at;
	const gridGroups = useMemo(() => groupByMonth(grid, sentAt), [grid]);
	const listGroups = useMemo(() => groupByMonth(list, sentAt), [list]);
	const dateFmt = useMemo(() => new Intl.DateTimeFormat(locale, { dateStyle: 'medium' }), [locale]);

	const searchLabel = t(filter === 'links' ? 'channel.files.search_links' : 'channel.files.search');

	return (
		<div className={cn('flex min-w-0 flex-col gap-4', className)} data-testid="channel-files">
			<SegmentedTabs
				value={filter}
				onChange={setFilter}
				label={t('channel.files.title')}
				options={filters.map((f) => ({ id: f, label: t(`channel.files.filter_${f}`) }))}
			/>

			<div className="relative">
				<IconSearch size={14} className="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
				<Input
					value={query}
					onChange={(e) => setQuery(e.target.value)}
					placeholder={searchLabel}
					aria-label={searchLabel}
					className="rounded-lg ps-9"
				/>
			</div>

			{filter === 'links' && (
				<ChannelLinksList
					rows={links}
					memberNames={memberNames}
					scanning={history.scanning}
					complete={history.complete}
					failed={history.failed}
					onScanMore={history.scanMore}
					onJump={onJumpToMessage}
				/>
			)}

			{filter !== 'links' && files.isLoading && <IconLoader className="animate-spin text-muted-foreground" />}
			{filter !== 'links' && files.isError && <p className="text-sm text-destructive">{t('channel.files.load_failed')}</p>}
			{filter !== 'links' && !files.isLoading && !files.isError && visible === 0 && (entries.length === 0 || items.length > 0) && !files.hasNextPage && (
				<EmptyState
					illustration={NoFilesDoodle}
					title={t('channel.files.empty')}
					description={query ? undefined : t('channel.files.empty_hint')}
					className="py-8"
				/>
			)}

			{gridGroups.map((g) => (
				<section key={g.key} className="flex flex-col gap-1.5" aria-label={monthLabel(g.date, locale)}>
					<h3 className="px-1 text-xs font-medium uppercase tracking-wide text-muted-foreground">{monthLabel(g.date, locale)}</h3>
					<ul className="grid grid-cols-3 gap-0.5 overflow-hidden rounded-xl sm:grid-cols-4" aria-label={t(`channel.files.filter_${filter}`)}>
						{g.items.map((i) => (
							<li key={i.entry.id}>
								<button
									type="button"
									onClick={() => setOpen(i)}
									title={i.name}
									className={cn(
										'relative flex aspect-square w-full items-center justify-center overflow-hidden bg-accent',
										'focus-visible:outline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary',
									)}
								>
									{i.thumbUrl ? (
										<img src={i.thumbUrl} alt={i.name} className="h-full w-full object-cover" draggable={false} />
									) : (
										<IconFile size={22} className="text-muted-foreground" />
									)}
									{i.animated && (
										<span className="absolute start-1 top-1 rounded bg-overlay/60 px-1 py-0.5 text-[10px] font-semibold leading-none text-overlay-foreground">
											{t('gifs.badge')}
										</span>
									)}
									{i.mime.startsWith('video/') && (
										<>
											<span className="absolute inset-0 flex items-center justify-center">
												<IconPlay size={16} className="rounded-full bg-overlay/55 p-1.5 text-overlay-foreground box-content" />
											</span>
											{i.durationSec !== undefined && (
												<span className="absolute bottom-1 start-1 rounded bg-overlay/60 px-1 py-0.5 text-[10px] font-medium leading-none tabular-nums text-overlay-foreground">
													{formatDuration(i.durationSec)}
												</span>
											)}
										</>
									)}
								</button>
							</li>
						))}
					</ul>
				</section>
			))}

			{listGroups.map((g) => (
				<GroupedSection key={g.key} title={monthLabel(g.date, locale)} tone="background">
					{g.items.map((i) => {
						const Icon = KIND_ICON[fileKind(i.mime, i.name)];
						return (
							<button
								key={i.entry.id}
								type="button"
								onClick={() => setOpen(i)}
								className="flex w-full items-center gap-3 py-2.5 text-start transition-colors hover:bg-hover"
							>
								<span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-link">
									<Icon size={20} />
								</span>
								<span className="min-w-0 flex-1">
									<span className="block truncate text-sm font-medium text-foreground">
										{i.name || t('channel.files.unnamed')}
									</span>
									<span className="block truncate text-xs text-muted-foreground">
										{formatFileSize(i.size)}
										{i.durationSec !== undefined && ` · ${formatDuration(i.durationSec)}`}
										{' · '}
										<bdi>{dateFmt.format(new Date(i.entry.message_sent_at))}</bdi>
									</span>
									{i.caption && <span className="block truncate text-xs text-muted-foreground">{i.caption}</span>}
								</span>
							</button>
						);
					})}
				</GroupedSection>
			))}

			{filter !== 'links' && files.hasNextPage && (
				<Button
					type="button"
					variant="ghost"
					size="sm"
					disabled={files.isFetchingNextPage}
					onClick={() => void files.fetchNextPage()}
				>
					{files.isFetchingNextPage && <IconLoader className="me-2 h-4 w-4 animate-spin" />}
					{t('common.load_more')}
				</Button>
			)}

			{open && (
				<ModalShell
					open
					onOpenChange={(o) => !o && setOpen(null)}
					title={open.name || t('channel.files.unnamed')}
					size="md"
				>
					<div className="p-4">
						<FileBubble msg={open.message} />
					</div>
				</ModalShell>
			)}
		</div>
	);
}
