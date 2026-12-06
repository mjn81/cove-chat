import { useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useInfiniteQuery } from '@tanstack/react-query';
import { FileIcon, FolderOpen, Loader2, Mic, Play, Search } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { EmptyState } from '@/components/empty-state';
import { ModalShell } from '@/components/modal-shell';
import { apiChannelFiles, type ChannelFileKind } from '@/api/client';
import { cn } from '@/lib/utils';
import { useHistoryIndex } from '@/hooks/useHistoryIndex';
import { filterLinkRows, linkRows } from '@/lib/history-filter';
import { domainOf } from '@/lib/link-extract';
import { ChannelLinksList } from './ChannelLinksList';
import { FileBubble } from '../FileBubble';
import { describeEntry, filterByName, type FileItem } from './channel-files';

type Filter = 'all' | 'media' | 'gifs' | 'audio' | 'documents' | 'links';

const FILTER_KIND: Record<Filter, ChannelFileKind | undefined> = {
	all: undefined,
	media: 'media',
	gifs: 'media', // animated images are told apart on the client, from the decrypted metadata
	audio: 'audio',
	documents: 'document',
	links: undefined, // links are found on this device, not asked of the server
};

function formatSize(bytes: number): string {
	if (bytes >= 1 << 20) return `${(bytes / (1 << 20)).toFixed(1)} MB`;
	return `${Math.max(1, Math.round(bytes / 1024))} KB`;
}

/** Files, voice and video messages of a channel: filter chips, a media grid, a document list, search by name. */
export function ChannelFilesTab({
	channelId,
	memberNames,
	onJumpToMessage,
}: {
	channelId: string;
	/** User id to display name, for the sender shown on a link. */
	memberNames?: Record<string, string>;
	/** Scrolls the chat to a message (the Links tab offers it on every link). */
	onJumpToMessage?: (messageId: string) => void;
}) {
	const { t } = useTranslation();
	const [filter, setFilter] = useState<Filter>('all');
	const [query, setQuery] = useState('');
	const [items, setItems] = useState<FileItem[]>([]);
	const [open, setOpen] = useState<FileItem | null>(null);

	const files = useInfiniteQuery({
		queryKey: ['channel-files', channelId, FILTER_KIND[filter] ?? 'all'],
		queryFn: ({ pageParam }) => apiChannelFiles(channelId, FILTER_KIND[filter], pageParam),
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
		return filter === 'media' ? named.filter((i) => !i.animated) : named;
	}, [items, query, filter]);
	const grid = shown.filter((i) => i.mime.startsWith('image/') || i.mime.startsWith('video/'));
	const list = shown.filter((i) => !(i.mime.startsWith('image/') || i.mime.startsWith('video/')));

	const chips: Filter[] = ['all', 'media', 'gifs', 'audio', 'documents', 'links'];

	return (
		<div className="flex min-w-0 flex-col gap-3" data-testid="channel-files">
			<div className="flex flex-wrap gap-2" role="tablist" aria-label={t('channel.files.title')}>
				{chips.map((c) => (
					<Button
						key={c}
						type="button"
						size="sm"
						role="tab"
						aria-selected={filter === c}
						variant={filter === c ? 'default' : 'secondary'}
						onClick={() => setFilter(c)}
					>
						{t(`channel.files.filter_${c}`)}
					</Button>
				))}
			</div>

			<div className="relative">
				<Search size={14} className="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
				<Input
					value={query}
					onChange={(e) => setQuery(e.target.value)}
					placeholder={t(filter === 'links' ? 'channel.files.search_links' : 'channel.files.search')}
					aria-label={t(filter === 'links' ? 'channel.files.search_links' : 'channel.files.search')}
					className="ps-9"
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

			{filter !== 'links' && files.isLoading && <Loader2 className="animate-spin text-muted-foreground" />}
			{filter !== 'links' && files.isError && <p className="text-sm text-destructive">{t('channel.files.load_failed')}</p>}
			{filter !== 'links' && !files.isLoading && !files.isError && shown.length === 0 && (entries.length === 0 || items.length > 0) && (
				<EmptyState
					icon={<FolderOpen />}
					title={t('channel.files.empty')}
					description={query ? undefined : t('channel.files.empty_hint')}
					className="py-8"
				/>
			)}

			{filter !== 'links' && grid.length > 0 && (
				<ul className="grid grid-cols-3 gap-2 sm:grid-cols-4" aria-label={t('channel.files.filter_media')}>
					{grid.map((i) => (
						<li key={i.entry.id}>
							<button
								type="button"
								onClick={() => setOpen(i)}
								title={i.name}
								className={cn(
									'relative flex aspect-square w-full items-center justify-center overflow-hidden rounded-md border border-border bg-muted',
									'focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary',
								)}
							>
								{i.thumbUrl ? (
									<img src={i.thumbUrl} alt={i.name} className="h-full w-full object-cover" draggable={false} />
								) : (
									<FileIcon size={22} className="text-muted-foreground" />
								)}
								{i.animated && (
									<span className="absolute start-1 top-1 rounded bg-overlay/60 px-1 py-0.5 text-[10px] font-semibold leading-none text-overlay-foreground">
										{t('gifs.badge')}
									</span>
								)}
								{i.mime.startsWith('video/') && (
									<Play size={18} className="absolute bottom-1 end-1 rounded-full bg-overlay/70 p-0.5 text-overlay-foreground" />
								)}
							</button>
						</li>
					))}
				</ul>
			)}

			{filter !== 'links' && list.length > 0 && (
				<ul className="divide-y divide-border rounded-lg border border-border bg-card text-sm">
					{list.map((i) => (
						<li key={i.entry.id}>
							<button
								type="button"
								onClick={() => setOpen(i)}
								className="flex w-full items-center gap-3 px-3 py-2 text-start hover:bg-accent"
							>
								{i.mime.startsWith('audio/') ? <Mic size={18} className="shrink-0 text-primary" /> : <FileIcon size={18} className="shrink-0 text-primary" />}
								<span className="min-w-0 flex-1">
									<span className="block truncate font-medium text-foreground">
										{i.name || t('channel.files.unnamed')}
									</span>
									{i.caption && <span className="block truncate text-xs text-muted-foreground">{i.caption}</span>}
								</span>
								<span className="shrink-0 text-xs text-muted-foreground">{formatSize(i.size)}</span>
							</button>
						</li>
					))}
				</ul>
			)}

			{filter !== 'links' && files.hasNextPage && (
				<Button
					type="button"
					variant="ghost"
					size="sm"
					disabled={files.isFetchingNextPage}
					onClick={() => void files.fetchNextPage()}
				>
					{files.isFetchingNextPage && <Loader2 className="me-2 h-4 w-4 animate-spin" />}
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
