import { memo, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { type CoveIcon, IconClock, IconClose, IconDumbbell, IconFlag, IconLeaf, IconLightbulb, IconLoader, IconPalette, IconPlane, IconSearch, IconShapes, IconSmile, IconSparkles, IconUtensils } from '@cove/icons';

import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Select, SelectContent, SelectItem, SelectTrigger } from '@/components/ui/select';
import { useDebounce } from '@/hooks/use-debounce';
import { useElementSize } from '@/hooks/use-element-size';
import { cn } from '@/lib/utils';
import { useActiveEmojiStyleId, useCustomEmoji, useEmojiStyles, useFallbackStyleId, useLoadedEmojiStyle } from '../hooks/use-emoji';
import { useEmojiSettings } from '../store/emoji.store';
import type { LoadedEmojiStyle } from '../types/emoji.types';
import { NATIVE_STYLE } from '../utils/emoji-settings';
import { CUSTOM_EMOJI_RE, emojiKey } from '../utils/emoji-text';
import { gridHeight, pickerColumns } from '../utils/grid-layout';
import { stepIndex, type GridKey } from '../utils/insert-text';
import { getPickerCategories } from '../utils/picker-cache';
import { searchEmoji, type PickerCategory } from '../utils/picker-data';
import { hasGaps } from '../utils/sprite';
import { CustomEmojiImage, EmojiSprite } from './emoji';

/** Row height in px; columns share the full width equally, so emoji are evenly spaced edge to edge. */
const ROW = 38;
const EMOJI_SIZE = 26;
/** Height of a category title in px; sections are sized from it so placeholders match the real thing. */
const HEADING = 30;

/** One sample per skin tone, shown on the tone button and in its menu. */
const SKIN_SAMPLES = ['👋', '👋🏻', '👋🏼', '👋🏽', '👋🏾', '👋🏿'];

const CATEGORY_ICONS: Record<string, CoveIcon> = {
	people: IconSmile,
	nature: IconLeaf,
	foods: IconUtensils,
	activity: IconDumbbell,
	places: IconPlane,
	objects: IconLightbulb,
	symbols: IconShapes,
	flags: IconFlag,
};

/** How an emoji was chosen: with the keyboard the panel keeps focus so arrow keys keep working. */
export interface EmojiPickInfo {
	keyboard: boolean;
}

interface EmojiPickerBodyProps {
	/** Called with the text to insert: the emoji character, or a `:name:` shortcode for a custom emoji. */
	onSelect: (text: string, info: EmojiPickInfo) => void;
	className?: string;
}

const megabytes = (bytes: number) => `${(bytes / (1024 * 1024)).toFixed(1)} MB`;

/** One emoji button. Memoised: the grid holds about two thousand of them and must not re-render on scroll. */
const Cell = memo(function Cell({
	pick,
	label,
	char,
	loaded,
	fallback,
}: {
	pick: string;
	label: string;
	char: string;
	loaded: LoadedEmojiStyle | null;
	fallback: LoadedEmojiStyle | null;
}) {
	return (
		<button
			type="button"
			data-pick={pick}
			title={label}
			aria-label={label}
			className="flex items-center justify-center rounded-lg hover:bg-accent focus-visible:bg-accent focus-visible:outline-none"
			style={{ height: ROW }}
		>
			<EmojiSprite char={char} size={EMOJI_SIZE} loaded={loaded} fallback={fallback} />
		</button>
	);
});

/** A custom emoji cell; picks the `:name:` shortcode. */
const CustomCell = memo(function CustomCell({ name, url }: { name: string; url: string }) {
	return (
		<button
			type="button"
			data-pick={`:${name}:`}
			title={`:${name}:`}
			aria-label={`:${name}:`}
			className="flex items-center justify-center rounded-lg hover:bg-accent focus-visible:bg-accent focus-visible:outline-none"
			style={{ height: ROW }}
		>
			<CustomEmojiImage name={name} url={url} size={EMOJI_SIZE} />
		</button>
	);
});

/** Skeleton shown only while the very first cold load is in flight. */
function PickerSkeleton({ cols }: { cols: number }) {
	return (
		<div className="grid gap-y-1 p-1" style={{ gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))` }} aria-hidden="true">
			{Array.from({ length: cols * 6 }, (_, i) => (
				<span key={i} className="mx-auto animate-pulse rounded-full bg-muted" style={{ width: EMOJI_SIZE - 4, height: EMOJI_SIZE - 4, marginBlock: 5 }} />
			))}
		</div>
	);
}

/**
 * The emoji grid, laid out like Telegram's: search with quick actions at the top, small muted category titles, a
 * dense grid whose column count follows the panel's measured width, and a bottom bar of category icons.
 *
 * Interaction: clicking an emoji inserts it and the panel stays open; the buttons do not take focus on mouse down, so
 * the composer keeps its caret. Arrow keys, Home and End move between emoji (mirrored in RTL) and Enter/Space pick.
 * Category data comes from a module-level cache and sections are virtualised, so opening is instant.
 *
 * @param onSelect - Receives the text to insert and how it was chosen.
 */
export default function EmojiPickerBody({ onSelect, className }: EmojiPickerBodyProps) {
	const { t } = useTranslation();
	const skin = useEmojiSettings((s) => s.skinTone);
	const setSkin = useEmojiSettings((s) => s.setSkinTone);
	const [categories, setCategories] = useState<PickerCategory[] | null>(null);
	const [query, setQuery] = useState('');
	const debounced = useDebounce(query.trim(), 120);
	const [activeSection, setActiveSection] = useState<string>('');
	const [showSkins, setShowSkins] = useState(false);
	const [scrollRef, scrollSize] = useElementSize<HTMLDivElement>();
	const cols = pickerColumns(scrollSize.width);
	const sectionRefs = useRef<Record<string, HTMLElement | null>>({});

	const recents = useEmojiSettings((s) => s.recents);
	const addRecent = useEmojiSettings((s) => s.addRecent);
	const setStyle = useEmojiSettings((s) => s.setStyle);
	const activeStyle = useActiveEmojiStyleId();
	const loaded = useLoadedEmojiStyle();
	const fallbackId = useFallbackStyleId();
	const { data: styles } = useEmojiStyles();
	const { items: customItems } = useCustomEmoji();

	useEffect(() => {
		let alive = true;
		getPickerCategories(skin).then((list) => alive && setCategories(list));
		return () => {
			alive = false;
		};
	}, [skin]);

	// Emoji the active style cannot draw (Noto has no flags or keycaps; Blobmoji, Fluent and FxEmojis miss newer
	// emoji in the first categories). The fallback sheet downloads as soon as one is on screen or likely to be: at once
	// when a gap sits in the ordinary categories or the recents, otherwise when the flags or symbols are reached.
	const ordinaryGaps = useMemo(() => {
		if (!loaded || !categories) return false;
		const keys = [
			...recents.filter((r) => !CUSTOM_EMOJI_RE.test(r)).map(emojiKey),
			...categories.filter((c) => c.id !== 'flags' && c.id !== 'symbols').flatMap((c) => c.emojis.map((e) => emojiKey(e.native))),
		];
		return hasGaps(loaded.index, keys);
	}, [loaded, categories, recents]);
	const needsFallback = !!loaded && (ordinaryGaps || debounced !== '' || activeSection === 'flags' || activeSection === 'symbols');
	const fallback = useLoadedEmojiStyle(fallbackId ?? undefined, needsFallback);

	const results = useMemo(() => (categories && debounced ? searchEmoji(categories, debounced) : null), [categories, debounced]);
	const customResults = useMemo(
		() => (debounced ? customItems.filter((c) => c.name.includes(debounced.toLowerCase().replace(/\s+/g, '_'))) : []),
		[customItems, debounced],
	);
	const customByName = useMemo(() => new Map(customItems.map((c) => [c.name, c])), [customItems]);

	const cellFor = (entry: string) => {
		const m = CUSTOM_EMOJI_RE.exec(entry);
		if (m && entry === m[0]) {
			const item = customByName.get(m[1]);
			return item ? <CustomCell key={`c:${entry}`} name={item.name} url={item.url} /> : null;
		}
		return <Cell key={entry} pick={entry} label={entry} char={entry} loaded={loaded} fallback={fallback} />;
	};

	const sections: { id: string; title: string; icon: CoveIcon; cells: React.ReactNode[] }[] = [];
	if (recents.length > 0) sections.push({ id: 'recent', title: t('emoji.picker.recent'), icon: IconClock, cells: recents.map(cellFor).filter(Boolean) });
	if (customItems.length > 0) {
		sections.push({
			id: 'custom',
			title: t('emoji.picker.custom'),
			icon: IconSparkles,
			cells: customItems.map((c) => <CustomCell key={`c:${c.name}`} name={c.name} url={c.url} />),
		});
	}
	for (const category of categories ?? []) {
		sections.push({
			id: category.id,
			title: t(`emoji.categories.${category.id}`, { defaultValue: category.id }),
			icon: CATEGORY_ICONS[category.id] ?? IconSmile,
			cells: category.emojis.map((e) => <Cell key={e.id} pick={e.native} label={e.name} char={e.native} loaded={loaded} fallback={fallback} />),
		});
	}

	const pickFrom = (target: EventTarget | null, keyboard: boolean) => {
		const el = (target as HTMLElement | null)?.closest<HTMLElement>('[data-pick]');
		if (!el?.dataset.pick) return;
		addRecent(el.dataset.pick);
		onSelect(el.dataset.pick, { keyboard });
	};

	const buttons = () => Array.from(scrollRef.current?.querySelectorAll<HTMLElement>('[data-pick]') ?? []);

	const onKeyDown = (e: React.KeyboardEvent) => {
		const all = buttons();
		const index = all.indexOf(document.activeElement as HTMLElement);
		if (index < 0) return;
		const rtl = getComputedStyle(e.currentTarget).direction === 'rtl';
		let next = -1;
		if (e.key === 'ArrowLeft' || e.key === 'ArrowRight' || e.key === 'Home' || e.key === 'End') {
			next = stepIndex(index, all.length, e.key as GridKey, rtl);
		} else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
			// Geometry: the nearest button one row below or above, closest horizontally.
			const here = all[index].getBoundingClientRect();
			const down = e.key === 'ArrowDown';
			let best = Infinity;
			all.forEach((b, i) => {
				const r = b.getBoundingClientRect();
				const dy = down ? r.top - here.top : here.top - r.top;
				if (dy < 4) return;
				const score = dy * 1000 + Math.abs(r.left - here.left);
				if (score < best) {
					best = score;
					next = i;
				}
			});
		}
		if (next >= 0) {
			e.preventDefault();
			all[next].focus();
			all[next].scrollIntoView({ block: 'nearest' });
		}
	};

	const onScroll = useCallback(() => {
		const box = scrollRef.current;
		if (!box) return;
		const top = box.getBoundingClientRect().top + 8;
		let current = '';
		for (const [id, el] of Object.entries(sectionRefs.current)) {
			if (el && el.getBoundingClientRect().top <= top) current = id;
		}
		setActiveSection((prev) => (prev === current ? prev : current));
	}, [scrollRef]);

	const styleOptions = styles?.enabled_styles ?? [];
	const styleLabel = (id: string) => {
		if (id === NATIVE_STYLE) return t('emoji.styles.native');
		const info = styles?.styles.find((s) => s.id === id);
		return info ? `${info.name} (${megabytes(info.sheet_bytes)})` : id;
	};
	const downloading = activeStyle !== NATIVE_STYLE && !loaded;
	const currentSection = activeSection || sections[0]?.id;
	const gridStyle = { gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))` };

	return (
		<div
			className={cn('flex h-[400px] w-full flex-col overflow-hidden rounded-2xl border border-border bg-popover text-popover-foreground', className)}
		>
			<div className="flex items-center gap-1 px-2 pb-1 pt-2">
				<div className="relative min-w-0 flex-1">
					<IconSearch size={16} className="pointer-events-none absolute start-2 top-1/2 -translate-y-1/2 text-muted-foreground" />
					<Input
						value={query}
						onChange={(e) => setQuery(e.target.value)}
						placeholder={t('emoji.picker.search')}
						aria-label={t('emoji.picker.search')}
						autoComplete="off"
						autoCorrect="off"
						autoCapitalize="off"
						spellCheck={false}
						className="h-9 border-0 bg-transparent ps-8 pe-7 text-sm shadow-none focus-visible:ring-0 focus-visible:ring-offset-0"
					/>
					{query && (
						<button
							type="button"
							onClick={() => setQuery('')}
							aria-label={t('emoji.picker.clear')}
							className="absolute end-1 top-1/2 flex h-5 w-5 -translate-y-1/2 items-center justify-center rounded-full text-muted-foreground hover:bg-accent hover:text-foreground"
						>
							<IconClose size={12} />
						</button>
					)}
				</div>
				<Popover open={showSkins} onOpenChange={setShowSkins}>
					<PopoverTrigger asChild>
						<button
							type="button"
							onMouseDown={(e) => e.preventDefault()}
							title={t('emoji.picker.skin_tone')}
							aria-label={t('emoji.picker.skin_tone')}
							className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full hover:bg-accent"
						>
							<EmojiSprite char={SKIN_SAMPLES[skin - 1]} size={20} loaded={loaded} fallback={fallback} />
						</button>
					</PopoverTrigger>
					<PopoverContent
						align="end"
						className="w-auto p-1"
						// Keep the caret in the composer: the tone menu must not take focus.
						onOpenAutoFocus={(e) => e.preventDefault()}
						onCloseAutoFocus={(e) => e.preventDefault()}
					>
						<div className="flex items-center gap-0.5" role="radiogroup" aria-label={t('emoji.picker.skin_tone')}>
							{SKIN_SAMPLES.map((c, i) => (
								<button
									key={c}
									type="button"
									role="radio"
									aria-checked={skin === i + 1}
									onMouseDown={(e) => e.preventDefault()}
									onClick={() => {
										setSkin(i + 1);
										setShowSkins(false);
									}}
									className={cn('flex h-8 w-8 items-center justify-center rounded-md hover:bg-accent', skin === i + 1 && 'bg-accent ring-1 ring-primary')}
								>
									<EmojiSprite char={c} size={20} loaded={loaded} fallback={fallback} />
								</button>
							))}
						</div>
					</PopoverContent>
				</Popover>
				{styleOptions.length > 1 && (
					<Select value={activeStyle} onValueChange={(v) => setStyle(v)}>
						<SelectTrigger
							className="h-9 w-9 shrink-0 justify-center rounded-full border-0 bg-transparent p-0 text-muted-foreground shadow-none hover:bg-accent [&>svg:last-child]:hidden"
							aria-label={t('emoji.picker.style')}
							title={t('emoji.picker.style')}
						>
							{downloading ? <IconLoader size={16} className="animate-spin" /> : <IconPalette size={16} />}
						</SelectTrigger>
						<SelectContent>
							{styleOptions.map((id) => (
								<SelectItem key={id} value={id}>
									{styleLabel(id)}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
				)}
			</div>

			<div
				ref={scrollRef}
				className="[scrollbar-width:thin] [scrollbar-color:hsl(var(--border))_transparent] flex-1 overflow-y-auto px-1.5"
				onScroll={onScroll}
				onKeyDown={onKeyDown}
				// Pressing an emoji must not move focus out of the composer, so the caret and selection survive.
				onMouseDown={(e) => (e.target as HTMLElement).closest('[data-pick]') && e.preventDefault()}
				onClick={(e) => pickFrom(e.target, e.detail === 0)}
			>
				{!categories ? (
					<PickerSkeleton cols={cols} />
				) : results ? (
					results.length + customResults.length === 0 ? (
						<p className="py-8 text-center text-sm text-muted-foreground">{t('emoji.picker.no_results')}</p>
					) : (
						<div className="grid py-1" style={gridStyle}>
							{customResults.map((c) => (
								<CustomCell key={`c:${c.name}`} name={c.name} url={c.url} />
							))}
							{results.map((e) => (
								<Cell key={e.id} pick={e.native} label={e.name} char={e.native} loaded={loaded} fallback={fallback} />
							))}
						</div>
					)
				) : (
					sections.map((s) => (
						<LazySection
							key={s.id}
							id={s.id}
							title={s.title}
							height={HEADING + gridHeight(s.cells.length, cols, ROW)}
							gridStyle={gridStyle}
							root={scrollRef}
							register={(el) => {
								sectionRefs.current[s.id] = el;
							}}
						>
							{s.cells}
						</LazySection>
					))
				)}
			</div>

			{!results && categories && (
				<div className="flex items-center justify-between gap-0.5 border-t border-border p-1">
					{sections.map((s) => (
						<button
							key={s.id}
							type="button"
							title={s.title}
							aria-label={s.title}
							aria-current={currentSection === s.id}
							onMouseDown={(e) => e.preventDefault()}
							onClick={() => sectionRefs.current[s.id]?.scrollIntoView({ block: 'start', behavior: 'smooth' })}
							className={cn(
								'flex h-9 flex-1 items-center justify-center rounded-lg transition-colors hover:text-foreground',
								currentSection === s.id ? 'bg-accent text-foreground' : 'text-muted-foreground',
							)}
						>
							<s.icon size={18} />
						</button>
					))}
				</div>
			)}
		</div>
	);
}

/**
 * One category. Its height is known up front, so while it is far outside the viewport it is an empty box of exactly
 * that height and its cells are not rendered at all (virtualisation by section); it fills in when it comes within
 * 600 px of the visible area. Sticky titles and scroll-to-category work as if everything were rendered.
 */
function LazySection({
	id,
	title,
	height,
	gridStyle,
	root,
	register,
	children,
}: {
	id: string;
	title: string;
	height: number;
	gridStyle: React.CSSProperties;
	root: React.RefObject<HTMLDivElement | null>;
	register: (el: HTMLElement | null) => void;
	children: React.ReactNode;
}) {
	const ref = useRef<HTMLElement | null>(null);
	const [near, setNear] = useState(id === 'recent' || id === 'custom' || id === 'people');
	useEffect(() => {
		const el = ref.current;
		if (!el || typeof IntersectionObserver === 'undefined') {
			setNear(true);
			return;
		}
		const observer = new IntersectionObserver(([entry]) => setNear(entry.isIntersecting), { root: root.current, rootMargin: '600px 0px' });
		observer.observe(el);
		return () => observer.disconnect();
	}, [root]);
	return (
		<section
			ref={(el) => {
				ref.current = el;
				register(el);
			}}
			style={{ minHeight: height }}
		>
			<h3 className="sticky top-0 z-10 flex items-center bg-popover/95 px-2 text-[13px] font-medium text-muted-foreground" style={{ height: HEADING }}>
				{title}
			</h3>
			{near && (
				<div className="grid" style={gridStyle}>
					{children}
				</div>
			)}
		</section>
	);
}
