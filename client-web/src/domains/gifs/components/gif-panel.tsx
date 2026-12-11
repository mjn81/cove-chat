import { memo, useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconClose, IconImageOff, IconLoader, IconSearch } from '@cove-suite/icons';

import { useElementSize } from '@/hooks/use-element-size';
import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { useAnimatedEnabled } from '@/domains/emoji/hooks/use-emoji';
import type { GifResult } from '../api/gifs.api';
import { useGifSearch } from '../hooks/use-gif-search';
import { useGifPreview } from '../utils/gif-media';
import { useStillFrame } from '../utils/gif-still';
import { gifColumns } from '../utils/gif-grid';

interface GifPanelProps {
	/** Called when the user picks a GIF (click, Enter or Space). */
	onSend: (gif: GifResult) => void;
}


interface TileProps {
	gif: GifResult;
	animated: boolean;
	onPick: (g: GifResult) => void;
	onKey: (e: React.KeyboardEvent<HTMLButtonElement>) => void;
}

const GifTile = memo(function GifTile({ gif, animated, onPick, onKey }: TileProps) {
	const { t } = useTranslation();
	const src = useGifPreview(gif.id);
	const still = useStillFrame(src, !animated);
	const shown = animated ? src : still;
	const label = gif.title ? t('gifs.send_title', { title: gif.title }) : t('gifs.send_untitled');
	return (
		<button
			type="button"
			data-gif-tile
			// Keep the caret in the composer when picking with the mouse.
			onMouseDown={(e) => e.preventDefault()}
			onClick={() => onPick(gif)}
			onKeyDown={onKey}
			title={gif.title || undefined}
			aria-label={label}
			className="group relative aspect-[4/3] overflow-hidden rounded-lg bg-muted outline-none ring-offset-2 ring-offset-popover focus-visible:ring-2 focus-visible:ring-ring"
		>
			{shown ? (
				<img src={shown} alt="" draggable={false} className="h-full w-full object-cover transition-transform group-hover:scale-105" />
			) : (
				<span aria-hidden="true" className="block h-full w-full animate-pulse bg-muted" />
			)}
		</button>
	);
});

/**
 * The GIF tab of the composer panel: a search box (debounced), the trending grid when it is empty, endless scrolling,
 * loading, empty and error states, the provider's credit line and full keyboard use (arrows move between tiles,
 * Enter or Space sends, Down from the search box enters the grid, Escape clears the box).
 *
 * @param onSend - Receives the picked GIF.
 */
export function GifPanel({ onSend }: GifPanelProps) {
	const { t } = useTranslation();
	const { data: serverInfo } = useGetServerInfo();
	const animated = useAnimatedEnabled();
	const [text, setText] = useState('');
	const search = useGifSearch(text, true);
	const { items, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading, isError, refetch, settling } = search;
	const [gridRef, size] = useElementSize<HTMLDivElement>();
	const columns = gifColumns(size.width);
	const scroller = useRef<HTMLDivElement>(null);
	const sentinel = useRef<HTMLDivElement>(null);
	const input = useRef<HTMLInputElement>(null);

	// Endless scroll: load the next page when the sentinel comes within a screen of the bottom.
	useEffect(() => {
		const el = sentinel.current;
		if (!el || !hasNextPage || typeof IntersectionObserver === 'undefined') return;
		const io = new IntersectionObserver(
			(entries) => {
				if (entries.some((e) => e.isIntersecting) && !isFetchingNextPage) void fetchNextPage();
			},
			{ root: scroller.current, rootMargin: '0px 0px 240px 0px' },
		);
		io.observe(el);
		return () => io.disconnect();
	}, [hasNextPage, isFetchingNextPage, fetchNextPage, items.length]);

	const tiles = useCallback(() => Array.from(scroller.current?.querySelectorAll<HTMLButtonElement>('[data-gif-tile]') ?? []), []);

	const onTileKey = useCallback(
		(e: React.KeyboardEvent<HTMLButtonElement>) => {
			const list = tiles();
			const i = list.indexOf(e.currentTarget);
			const rtl = getComputedStyle(document.documentElement).direction === 'rtl';
			const step: Record<string, number> = {
				ArrowRight: rtl ? -1 : 1,
				ArrowLeft: rtl ? 1 : -1,
				ArrowDown: columns,
				ArrowUp: -columns,
			};
			if (e.key === 'Home' || e.key === 'End') {
				e.preventDefault();
				list[e.key === 'Home' ? 0 : list.length - 1]?.focus();
				return;
			}
			const d = step[e.key];
			if (d === undefined) return;
			e.preventDefault();
			const next = i + d;
			if (next < 0) {
				input.current?.focus();
			} else if (next < list.length) {
				list[next].focus();
				list[next].scrollIntoView?.({ block: 'nearest' });
			} else if (hasNextPage && !isFetchingNextPage) {
				void fetchNextPage();
			}
		},
		[tiles, columns, hasNextPage, isFetchingNextPage, fetchNextPage],
	);

	const onInputKey = (e: React.KeyboardEvent<HTMLInputElement>) => {
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			tiles()[0]?.focus();
		} else if (e.key === 'Escape' && text) {
			// First Escape clears the box; with it empty the panel's own Escape handling closes the panel.
			e.preventDefault();
			e.stopPropagation();
			e.nativeEvent.stopImmediatePropagation();
			setText('');
		}
	};

	const showSkeleton = (isLoading || settling) && items.length === 0;
	const empty = !showSkeleton && !isError && items.length === 0;
	const attribution = serverInfo?.gifs?.attribution;

	return (
		<div className="flex h-full min-h-0 flex-col">
			<div className="p-2">
				<div className="relative">
					<IconSearch size={15} aria-hidden="true" className="pointer-events-none absolute inset-y-0 my-auto start-3 text-muted-foreground" />
					<input
						ref={input}
						type="search"
						value={text}
						onChange={(e) => setText(e.target.value)}
						onKeyDown={onInputKey}
						maxLength={50}
						placeholder={t('gifs.search_placeholder')}
						aria-label={t('gifs.search_label')}
						autoComplete="off"
						spellCheck={false}
						className="h-9 w-full rounded-full border border-field hover:border-input bg-background ps-9 pe-9 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-search-cancel-button]:hidden"
					/>
					{text && (
						<button
							type="button"
							onMouseDown={(e) => e.preventDefault()}
							onClick={() => {
								setText('');
								input.current?.focus();
							}}
							aria-label={t('gifs.clear')}
							className="absolute inset-y-0 my-auto end-2 flex h-6 w-6 items-center justify-center rounded-full text-muted-foreground hover:bg-accent hover:text-foreground"
						>
							<IconClose size={14} />
						</button>
					)}
				</div>
			</div>

			<div ref={scroller} className="min-h-0 flex-1 overflow-y-auto px-2 pb-2">
				<div ref={gridRef}>
					{!text.trim() && items.length > 0 && <p className="px-1 pb-1.5 text-xs font-medium text-muted-foreground">{t('gifs.trending')}</p>}
					<div
						role="group"
						aria-label={text.trim() ? t('gifs.results_label') : t('gifs.trending')}
						aria-busy={showSkeleton || isFetchingNextPage}
						className="grid gap-1.5"
						style={{ gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))` }}
					>
						{showSkeleton
							? Array.from({ length: columns * 3 }, (_, i) => <span key={i} data-testid="gif-skeleton" aria-hidden="true" className="aspect-[4/3] animate-pulse rounded-lg bg-muted" />)
							: items.map((g) => <GifTile key={g.id} gif={g} animated={animated} onPick={onSend} onKey={onTileKey} />)}
					</div>
				</div>

				{isError && items.length === 0 && (
					<div role="alert" className="flex flex-col items-center gap-2 px-6 py-10 text-center text-sm text-muted-foreground">
						<IconImageOff size={22} aria-hidden="true" />
						<p>{t('gifs.error')}</p>
						<button type="button" onClick={() => void refetch()} className="rounded-full bg-secondary px-3 py-1 text-xs font-medium text-secondary-foreground hover:bg-accent">
							{t('gifs.retry')}
						</button>
					</div>
				)}
				{empty && (
					<p role="status" className="px-6 py-10 text-center text-sm text-muted-foreground">
						{t('gifs.empty')}
					</p>
				)}
				{isFetchingNextPage && (
					<div role="status" aria-label={t('gifs.loading_more')} className="flex justify-center py-3 text-muted-foreground">
						<IconLoader size={16} className="animate-spin" />
					</div>
				)}
				{hasNextPage && !isFetchingNextPage && <div ref={sentinel} aria-hidden="true" className="h-px" />}
			</div>

			{attribution && <p className="border-t border-border px-3 py-1.5 text-center text-[11px] text-muted-foreground">{attribution}</p>}
		</div>
	);
}

export default GifPanel;
