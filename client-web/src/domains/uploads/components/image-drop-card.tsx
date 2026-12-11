import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCheck, IconClose, IconImage, IconUpload } from '@cove-suite/icons';

import { cn } from '@/lib/utils';
import { useUploadStats } from '../hooks/use-upload-stats';
import { usePointerOver, type DragPoint } from '../hooks/use-pointer-over';
import { formatBytes, formatEta, formatLoadedOfTotal, formatSpeed, middleEllipsis } from '../utils/upload-format';
import { DitherCanvas } from './dither-canvas';
import { DotGrid } from './dot-grid';

/** One image being uploaded, shown by {@link ImageUploadPanel}. */
export interface ImageUpload {
	/** Object URL (or any image URL) of the picture. */
	previewUrl: string;
	name: string;
	/** Bytes. */
	size: number;
	/** 0 to 100. */
	progress: number;
	status: 'encrypting' | 'uploading' | 'done' | 'failed';
	error?: string;
	/** Pixel size, when known; the panel reads it from the picture itself otherwise. */
	width?: number;
	height?: number;
}

interface PanelProps {
	upload: ImageUpload;
	onRemove?: () => void;
	/** Shorter picture, for the composer strip. */
	compact?: boolean;
	/** Called once the picture has its first frame. */
	onReady?: () => void;
	className?: string;
}

/** Thin bar whose leading edge is dithered: a few pixels of fading dots instead of a hard line. */
const DitherBar = ({ percent }: { percent: number }) => {
	const p = Math.min(100, Math.max(0, percent));
	const edge = p >= 100 ? 0 : 18;
	return (
		<div className="relative h-2 w-full overflow-hidden rounded-[2px] bg-muted" role="presentation">
			<div
				className="absolute inset-y-0 start-0 bg-primary transition-[width] duration-200 ease-out motion-reduce:transition-none"
				style={{ width: `calc(${p}% - ${edge}px)`, maxWidth: '100%' }}
			/>
			{edge > 0 && p > 0 && (
				<div
					className="absolute inset-y-0 w-[18px] bg-primary transition-[inset-inline-start] duration-200 ease-out motion-reduce:transition-none rtl:-scale-x-100"
					style={{
						insetInlineStart: `max(0px, calc(${p}% - ${edge}px))`,
						WebkitMaskImage: 'radial-gradient(circle, #000 46%, transparent 52%), linear-gradient(to right, #000, transparent)',
						maskImage: 'radial-gradient(circle, #000 46%, transparent 52%), linear-gradient(to right, #000, transparent)',
						WebkitMaskSize: '3px 3px, 100% 100%',
						maskSize: '3px 3px, 100% 100%',
						WebkitMaskComposite: 'source-in',
						maskComposite: 'intersect',
					}}
				/>
			)}
		</div>
	);
};

/**
 * The upload state of the image card: the picture developing from coarse monochrome blocks to full colour, the file
 * name, speed and time left, a dithered progress bar, and at the end the green "Uploaded" line with a remove button.
 */
export const ImageUploadPanel = ({ upload, onRemove, compact, onReady, className }: PanelProps) => {
	const { t } = useTranslation();
	const [natural, setNatural] = useState<{ w: number; h: number } | null>(null);
	// Removing runs the picture backwards (fine pixels, then coarse 1-bit blocks) before the card empties.
	const [leaving, setLeaving] = useState<number | null>(null);
	const leaveFrame = useRef(0);
	useEffect(() => () => cancelAnimationFrame(leaveFrame.current), []);
	const remove = () => {
		if (!onRemove) return;
		if (typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			onRemove();
			return;
		}
		const start = performance.now();
		const step = (now: number) => {
			const k = Math.min(1, (now - start) / 420);
			setLeaving(100 * (1 - k) ** 1.5);
			if (k < 1) leaveFrame.current = requestAnimationFrame(step);
			else onRemove();
		};
		leaveFrame.current = requestAnimationFrame(step);
	};
	const done = upload.status === 'done';
	const failed = upload.status === 'failed';
	const sending = upload.status === 'uploading';
	const stats = useUploadStats(upload.progress, upload.size, sending);
	const shownProgress = leaving ?? (done ? 100 : upload.status === 'encrypting' ? 0 : upload.progress);
	const width = upload.width ?? natural?.w;
	const height = upload.height ?? natural?.h;
	const sizeText = formatLoadedOfTotal(stats.loaded, upload.size);
	const eta = stats.eta === null ? null : formatEta(stats.eta);

	return (
		<div className={cn('w-full', className)} data-testid="image-upload-panel">
			<div className={cn('relative overflow-hidden bg-card', compact ? 'h-[132px] rounded-xl' : 'h-[260px] rounded-[20px]')}>
				<DitherCanvas
					src={upload.previewUrl}
					progress={shownProgress}
					onSize={(w, h) => setNatural({ w, h })}
					onReady={onReady}
					className="block h-full w-full bg-card text-foreground"
				/>
				{done && <div className="pointer-events-none absolute inset-x-0 bottom-0 h-px bg-popover/70" />}
			</div>
			<div className={cn('px-1.5 pb-1', compact ? 'pt-2' : 'pt-3')}>
				<div className="flex items-baseline justify-between gap-3">
					<span dir="ltr" className={cn('min-w-0 flex-1 whitespace-nowrap font-mono text-foreground', compact ? 'text-[11px]' : 'text-[13px]')} title={upload.name}>
						{middleEllipsis(upload.name, compact ? 38 : 44)}
					</span>
					{done && onRemove ? (
						<button
							type="button"
							onClick={remove}
							aria-label={t('uploads.remove')}
							className="-my-1 flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground transition hover:text-foreground"
						>
							<IconClose size={13} />
						</button>
					) : null}
				</div>
				<div className={cn('mt-1 flex items-center gap-1.5 tabular-nums', compact ? 'text-[11px]' : 'text-[12px]')}>
					{done ? (
						<span className="flex items-center gap-1.5 text-success" data-testid="upload-done">
							<IconCheck size={13} strokeWidth={2.5} />
							<bdi dir="ltr">
								{t('uploads.uploaded')} · {formatBytes(upload.size)}
								{width && height ? ` · ${width} × ${height}` : ''}
							</bdi>
						</span>
					) : failed ? (
						<span className="text-destructive">{upload.error || t('uploads.failed')}</span>
					) : upload.status === 'encrypting' ? (
						<span className="text-muted-foreground">{t('uploads.encrypting')}</span>
					) : (
						<span className="flex w-full items-baseline justify-between gap-3 text-muted-foreground">
							<bdi dir="ltr">{t('uploads.of_total', sizeText)}</bdi>
							{stats.speed > 0 && eta ? (
								<bdi dir="ltr" className="whitespace-nowrap">
									{formatSpeed(stats.speed)} · {t(`uploads.eta_${eta.unit}`, { n: eta.value })}
								</bdi>
							) : null}
						</span>
					)}
				</div>
				<div className="mt-2.5">
					<DitherBar percent={shownProgress} />
				</div>
			</div>
		</div>
	);
};

interface CardProps {
	/** Largest accepted file, in MB, shown in the hint. */
	maxMB: number;
	/** Opens the file picker; makes "browse" a button. */
	onBrowse?: () => void;
	/** Dropped files. Giving it makes the card a drop target of its own (used outside the chat overlay). */
	onFiles?: (files: File[]) => void;
	/** A file drag is in progress somewhere over the window (the chat overlay). */
	dragging?: boolean;
	/** Text on the chip that follows the pointer. */
	dragLabel?: string;
	/** Set while an image is uploading or done; the empty card is shown without it. */
	upload?: ImageUpload | null;
	onRemove?: () => void;
	/** Label for the accepted types, e.g. `JPG, PNG or HEIC`. */
	typesLabel?: string;
	className?: string;
}

/**
 * The image drop zone: a white card holding an inset dashed panel with a dot texture. While files are dragged over it
 * the border darkens and the dots swell into a halo around the pointer, with a small tilted chip next to it. With
 * `upload` set it becomes the upload panel.
 */
export const ImageDropCard = ({ maxMB, onBrowse, onFiles, dragging = false, dragLabel, upload, onRemove, typesLabel, className }: CardProps) => {
	const { t } = useTranslation();
	const ref = useRef<HTMLDivElement>(null);
	const panelRef = useRef<HTMLDivElement>(null);
	const chip = useRef<HTMLDivElement>(null);
	// The drag chip follows the pointer by moving its transform, once per frame, without re-rendering the card.
	const moveChip = useCallback((p: DragPoint | null) => {
		if (p && chip.current) chip.current.style.transform = `translate3d(${Math.round(p.x + 18)}px, ${Math.round(p.y + 12)}px, 0) rotate(-4deg)`;
	}, []);
	const { over, point } = usePointerOver(panelRef, dragging || !!onFiles, 0, moveChip);
	const [ownOver, setOwnOver] = useState(false);

	return (
		<div
			ref={ref}
			data-upload-zone
			data-testid="image-drop-card"
			data-over={over || ownOver ? 'true' : undefined}
			className={cn(
				'relative w-full max-w-[448px] rounded-[28px] bg-popover p-3 shadow-[0_18px_50px_-18px_rgba(0,0,0,0.35)] ring-1 ring-border/50',
				className,
			)}
			onDragEnter={onFiles ? () => setOwnOver(true) : undefined}
			onDragLeave={onFiles ? () => setOwnOver(false) : undefined}
			onDragOver={onFiles ? (e) => e.preventDefault() : undefined}
			onDrop={
				onFiles
					? (e) => {
							e.preventDefault();
							e.stopPropagation();
							setOwnOver(false);
							const files = Array.from(e.dataTransfer.files);
							if (files.length) onFiles(files);
						}
					: undefined
			}
		>
			{upload ? (
				<ImageUploadPanel upload={upload} onRemove={onRemove} />
			) : (
				<div
					ref={panelRef}
					className={cn(
						'relative h-[260px] rounded-[20px] border border-dashed bg-muted/60 transition-colors duration-150',
						over ? 'border-foreground' : 'border-muted-foreground/40',
					)}
				>
					<div className="absolute inset-0 overflow-hidden rounded-[19px]">
						<DotGrid point={point} active={over} className="block text-muted-foreground" />
					</div>
					<div className="absolute inset-0 flex flex-col items-center justify-center gap-0 px-4 text-center">
						<span className="mb-4 flex h-[52px] w-[52px] items-center justify-center rounded-2xl bg-popover text-foreground shadow-[0_2px_10px_rgba(0,0,0,0.12)]">
							<IconUpload size={20} strokeWidth={2} />
						</span>
						<span className="text-[17px] font-semibold leading-tight text-foreground">{t('uploads.drop_image')}</span>
						<span className="mt-2 text-[13px] text-muted-foreground">
							{t('uploads.or')}{' '}
							{onBrowse ? (
								<button
									type="button"
									onClick={onBrowse}
									className="pointer-events-auto text-foreground underline underline-offset-2 hover:text-primary"
								>
									{t('uploads.browse')}
								</button>
							) : (
								<span className="text-foreground underline underline-offset-2">{t('uploads.browse')}</span>
							)}{' '}
							· {typesLabel ?? t('uploads.image_types')}, {t('uploads.up_to', { size: maxMB })}
						</span>
					</div>
					{over && (
						<div
							ref={(el) => {
								chip.current = el;
								// First frame: place it where the pointer already is, before the next move arrives.
								if (el) moveChip(point.current);
							}}
							className="pointer-events-none absolute top-0 z-20 flex items-center gap-2 rounded-lg bg-popover py-1.5 pe-3 ps-1.5 shadow-[0_6px_20px_rgba(0,0,0,0.22)] ring-1 ring-border/60 will-change-transform"
							style={{ left: 0 }}
							data-testid="drag-chip"
						>
							<span className="flex h-7 w-7 items-center justify-center rounded-md bg-muted text-muted-foreground">
								<IconImage size={15} />
							</span>
							<span dir="ltr" className="whitespace-nowrap font-mono text-[11px] text-foreground">
								{dragLabel ?? t('uploads.release')}
							</span>
						</div>
					)}
				</div>
			)}
		</div>
	);
};
