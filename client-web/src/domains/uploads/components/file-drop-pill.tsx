import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCheck, IconCloudUpload } from '@cove-suite/icons';

import { useMediaQuery } from '@/hooks/useMediaQuery';
import { cn } from '@/lib/utils';
import { FileTypeIcon } from './file-type-icon';
import type { FileKind } from '../utils/file-kind';

/**
 * - `idle`: "Drop file to upload".
 * - `over`: a file is on the pill; the outline bulges around the document and the label empties.
 * - `uploading`: the document slides along the pill with the percentage above it.
 * - `done`: green fill from the start side, then a compact "Uploaded" pill with a few bubbles.
 */
export type PillPhase = 'idle' | 'over' | 'uploading' | 'done';

interface FileDropPillProps {
	phase: PillPhase;
	/** Shown beside the document while it is over or uploading. */
	fileName?: string;
	/** Name the document icon takes its extension badge from, when the file name is not known yet. */
	iconName?: string;
	/** Used for the document icon's badge when the name has no extension. */
	kind?: FileKind;
	/** 0 to 100. */
	progress?: number;
	/** Small text in the label area while a file is over the pill and its name is not known yet. */
	hint?: string;
	/** A shorter pill, for the composer strip. */
	compact?: boolean;
	className?: string;
}

/** The SVG filter that fuses the capsule and the blob around the document into one outline. Defined once per pill. */
const Goo = ({ id }: { id: string }) => (
	<svg width="0" height="0" className="pointer-events-none absolute" aria-hidden focusable="false">
		<defs>
			<filter id={id} x="-10%" y="-60%" width="120%" height="220%" colorInterpolationFilters="sRGB">
				<feGaussianBlur in="SourceGraphic" stdDeviation="6" result="blur" />
				<feColorMatrix in="blur" type="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 20 -9" />
			</filter>
		</defs>
	</svg>
);

const BUBBLES = [
	{ x: 78, delay: 0, size: 9 },
	{ x: 88, delay: 90, size: 6 },
	{ x: 70, delay: 170, size: 5 },
];

/**
 * The file drop pill: a white capsule with an upload segment and a label segment. A dragged file makes the outline
 * bulge (a goo filter, so the shapes melt together) and the document sinks in; while uploading the document slides
 * along with the percentage above it; on completion the pill fills green and shrinks to "Uploaded". Positions use
 * logical offsets, so it mirrors in right-to-left layouts. Under reduced motion everything fades instead.
 */
export const FileDropPill = ({ phase, fileName = '', iconName, kind, progress = 0, hint, compact, className }: FileDropPillProps) => {
	const { t } = useTranslation();
	const reduced = useMediaQuery('(prefers-reduced-motion: reduce)');
	const gooId = `cove-goo-${useId().replace(/\W/g, '')}`;
	const [compactDone, setCompactDone] = useState(false);
	// The goo filter re-rasterises its layer every frame it moves, so it is on only while the blob exists: from the
	// moment a file is held until the retract transition has finished. Idle and finished pills carry no filter.
	const [gooOn, setGooOn] = useState(false);
	// The blob and the document slide with a transform (compositor-only), so they need the track length in pixels
	// and which way "forward" points: measured when the pill is laid out or resized, never while it is moving.
	const track = useRef<HTMLDivElement>(null);
	const [lane, setLane] = useState({ width: 0, rtl: false });
	useLayoutEffect(() => {
		const el = track.current;
		if (!el) return;
		const measure = () => {
			const width = el.clientWidth;
			const rtl = getComputedStyle(el).direction === 'rtl';
			setLane((l) => (l.width === width && l.rtl === rtl ? l : { width, rtl }));
		};
		measure();
		const ro = new ResizeObserver(measure);
		ro.observe(el);
		return () => ro.disconnect();
	}, []);

	useEffect(() => {
		if (phase !== 'done') return;
		const timer = setTimeout(() => setCompactDone(true), reduced ? 0 : 650);
		return () => {
			clearTimeout(timer);
			setCompactDone(false);
		};
	}, [phase, reduced]);

	const shrunk = phase === 'done' && compactDone;
	const filled = phase === 'done';
	const holding = phase === 'over' || phase === 'uploading';

	useEffect(() => {
		if (holding) {
			// eslint-disable-next-line react-hooks/set-state-in-effect
			setGooOn(true);
			return;
		}
		const timer = setTimeout(() => setGooOn(false), reduced ? 0 : 600);
		return () => clearTimeout(timer);
	}, [holding, reduced]);
	const slide = phase === 'uploading' ? Math.min(100, Math.max(0, progress)) / 100 : 0;
	const pill = compact ? { h: 60, icon: 30, blob: 52, text: 'text-[14px]' } : { h: 84, icon: 42, blob: 70, text: 'text-[21px]' };
	const iconW = pill.icon;
	const travelX = Math.round(Math.max(0, lane.width - pill.blob) * slide * (lane.rtl ? -1 : 1));
	const over = phase === 'over';
	const uploading = phase === 'uploading';
	// While a file is held over the pill the surfaces take a light tint of the primary colour.
	const surface = over ? 'bg-[color-mix(in_srgb,hsl(var(--primary))_22%,hsl(var(--card)))]' : 'bg-card';
	const segment = over ? 'bg-primary/10' : 'bg-secondary';
	// The dashed outline, bulging over the left segment like the blob under it. Mirrored for right-to-left.
	const W = Math.max(lane.width, pill.blob * 2);
	const H = pill.h;
	const r = H / 2;
	const cx = pill.blob / 2;
	const bw = pill.blob * 0.55;
	// Where the bump leaves the capsule: on the flat top, or on the rounded end when the bump starts before it.
	const x0 = Math.max(3, cx - bw);
	const y0 = x0 < r ? r - Math.sqrt(r * r - (r - x0) ** 2) : 0;
	const bh = Math.round(H * 0.2);
	const outline = [
		`M ${x0} ${y0}`,
		`C ${x0 + bw * 0.5} ${y0} ${cx - bw * 0.3} ${-bh} ${cx} ${-bh}`,
		`C ${cx + bw * 0.3} ${-bh} ${cx + bw * 0.5} 0 ${cx + bw} 0`,
		`H ${W - r}`,
		`A ${r} ${r} 0 0 1 ${W - r} ${H}`,
		`H ${r}`,
		`A ${r} ${r} 0 0 1 ${x0} ${y0}`,
		'Z',
	].join(' ');
	const motion = reduced ? '' : 'transition-all duration-500 ease-[cubic-bezier(0.34,1.4,0.64,1)]';

	return (
		<div
			data-upload-zone
			data-testid="file-drop-pill"
			data-phase={phase}
			className={cn('relative mx-auto flex flex-col items-center', className)}
			style={{ width: shrunk ? (compact ? 150 : 212) : '100%', maxWidth: compact ? 280 : 400, transition: reduced ? undefined : 'width 450ms cubic-bezier(0.34,1.3,0.64,1)' }}
		>
			<Goo id={gooId} />
			<style>{`
				@keyframes cove-bubble { 0% { transform: translateY(6px) scale(.4); opacity: 0 } 25% { opacity: 1 } 100% { transform: translateY(-34px) scale(1); opacity: 0 } }
				@media (prefers-reduced-motion: reduce) { .cove-bubble { display: none } }
			`}</style>
			<div ref={track} className="relative w-full" style={{ height: pill.h }}>
				{/* Outline layer: capsule plus the blob that bulges around the document, fused by the filter. */}
				<div
					className="absolute inset-0"
					style={{ filter: 'drop-shadow(0 0 0.75px hsl(var(--border))) drop-shadow(0 8px 14px hsl(var(--foreground) / 0.16))' }}
				>
					<div className="absolute inset-0" style={{ filter: gooOn || holding ? `url(#${gooId})` : undefined }}>
						<div className={cn('absolute inset-0 rounded-full transition-colors duration-200', surface)} />
						<div
							className={cn('absolute rounded-full transition-colors duration-200', surface, motion)}
							style={{
								insetInlineStart: 0,
								width: pill.blob,
								transform: `translateX(${travelX}px)`,
								top: holding ? -Math.round(pill.h * 0.2) : Math.round(pill.h * 0.3),
								bottom: uploading ? -Math.round(pill.h * 0.2) : Math.round(pill.h * 0.3),
								opacity: holding ? 1 : 0,
								transitionProperty: reduced ? 'opacity' : phase === 'uploading' ? 'transform, opacity' : 'all',
								transitionDuration: phase === 'uploading' ? '260ms' : undefined,
								transitionTimingFunction: phase === 'uploading' ? 'linear' : undefined,
							}}
						/>
					</div>
				</div>

				{/* Dashed outline while a file is held over the pill. */}
				<svg
					aria-hidden
					width={W}
					height={H}
					viewBox={`0 0 ${W} ${H}`}
					className={cn('pointer-events-none absolute start-0 top-0 overflow-visible transition-opacity duration-200', over ? 'opacity-100' : 'opacity-0', lane.rtl && '-scale-x-100')}
				>
					<path d={outline} fill="none" strokeWidth="1.5" strokeDasharray="5 4" className="stroke-primary" />
				</svg>

				{/* Inner segments. */}
				<div className={cn('absolute inset-[7px] flex transition-opacity duration-300', uploading ? 'gap-0' : 'gap-[7px]', shrunk && 'opacity-0')}>
					<div
						className={cn('flex items-center justify-center rounded-s-full text-foreground transition-colors duration-200', uploading ? 'rounded-e-none' : 'rounded-e-[14px]', over && 'text-primary', segment)}
						style={{ width: compact ? 44 : 72 }}
					>
						<IconCloudUpload key={uploading ? 'up' : 'rest'} size={compact ? 17 : 22} strokeWidth={1.8} className={cn(uploading && 'animate-in fade-in fill-mode-backwards delay-[900ms] duration-300 motion-reduce:animate-none')} />
					</div>
					<div className={cn('relative flex min-w-0 flex-1 items-center rounded-e-full px-5 font-medium text-foreground transition-colors duration-200', uploading ? 'rounded-s-none' : 'rounded-s-[14px]', segment, pill.text)}>
						{phase === 'idle' && <span className="truncate">{t('uploads.drop_file')}</span>}
						{over && <span className="truncate">{t('uploads.release')}</span>}
						{uploading && fileName && (
							<span className={cn('relative z-30 min-w-0 flex-1 truncate text-start transition-opacity duration-300', progress >= 100 && 'opacity-0')} dir="auto">
								{fileName}
							</span>
						)}
						{uploading && !fileName && hint && (
							<span className="min-w-0 flex-1 truncate text-center text-[0.6em] font-normal text-muted-foreground animate-in fade-in duration-300 motion-reduce:animate-none">
								{hint}
							</span>
						)}
					</div>
				</div>

				{/* Green fill, growing from the start side. */}
				<div className="pointer-events-none absolute inset-[7px] overflow-hidden rounded-full">
					<div
						className={cn(
							'flex h-full origin-left items-center justify-center bg-success text-success-foreground rtl:origin-right',
							reduced ? 'transition-opacity duration-300' : 'transition-transform duration-[600ms] ease-out',
						)}
						style={{ transform: reduced ? undefined : `scaleX(${filled ? 1 : 0})`, opacity: reduced ? (filled ? 1 : 0) : 1 }}
					>
						<span
							className={cn('flex items-center gap-2 font-semibold transition-opacity duration-300', pill.text, shrunk ? 'opacity-100' : 'opacity-0')}
							data-testid="pill-uploaded"
						>
							<IconCheck size={compact ? 15 : 20} strokeWidth={2.4} />
							{t('uploads.uploaded')}
						</span>
					</div>
				</div>
				{filled && !shrunk && (
					<span className="pointer-events-none absolute inset-[7px] flex items-center justify-center text-success-foreground animate-in zoom-in-50 duration-300 motion-reduce:animate-none">
						<IconCheck size={compact ? 24 : 34} strokeWidth={2.2} />
					</span>
				)}

				{/* The document, sliding along the pill while it uploads. */}
				<div
					className={cn('pointer-events-none absolute z-20 flex flex-col items-center', motion)}
					style={{
						insetInlineStart: 0,
						width: pill.blob,
						top: '50%',
						transform: `translateX(${travelX}px) translateY(${uploading ? '-50%' : '-170%'})`,
						opacity: uploading ? 0.62 : 0,
						transitionProperty: reduced ? 'opacity' : phase === 'uploading' ? 'opacity, transform' : 'all',
						transitionDuration: phase === 'uploading' ? '260ms' : undefined,
						transitionTimingFunction: phase === 'uploading' ? 'linear' : undefined,
					}}
				>
					{phase === 'uploading' && (
						<span
							className={cn(
								'absolute -top-7 whitespace-nowrap text-[15px] font-semibold tabular-nums',
								progress >= 100 ? 'text-success' : progress >= 70 ? 'text-warning' : 'text-muted-foreground',
							)}
							data-testid="pill-percent"
						>
							<bdi dir="ltr">{Math.round(progress)}%</bdi>
						</span>
					)}
					<FileTypeIcon name={fileName || iconName || 'file'} kind={kind} size={iconW} className="shrink-0" />
				</div>

				{/* Bubbles that rise off the compact pill. */}
				{shrunk &&
					BUBBLES.map((b) => (
						<span
							key={b.x}
							aria-hidden
							className="cove-bubble pointer-events-none absolute -top-1 rounded-full border border-success/60 bg-success/20"
							style={{
								insetInlineStart: `${b.x}%`,
								width: b.size,
								height: b.size,
								animation: `cove-bubble 900ms ${b.delay}ms ease-out both`,
							}}
						/>
					))}
			</div>
			<span className="sr-only" role="status">
				{phase === 'done' ? t('uploads.uploaded') : phase === 'uploading' ? `${Math.round(progress)}%` : ''}
			</span>
		</div>
	);
};
