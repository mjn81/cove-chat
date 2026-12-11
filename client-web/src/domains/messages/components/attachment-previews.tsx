import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconAlertCircle, IconClose, IconPlay } from '@cove-suite/icons';

import { cn } from '@/lib/utils';
import { AudioAttachmentCard } from '@/domains/uploads/components/audio-attachment-card';
import { FileDropPill, type PillPhase } from '@/domains/uploads/components/file-drop-pill';
import { FileTypeIcon } from '@/domains/uploads/components/file-type-icon';
import { ImageUploadPanel } from '@/domains/uploads/components/image-drop-card';
import { fileKind } from '@/domains/uploads/utils/file-kind';
import { formatBytes, formatDuration } from '@/domains/uploads/utils/upload-format';
import type { QueuedAttachment } from '../hooks/use-attachments';

/** Object URL for a file, revoked when the preview goes away (the old inline version leaked one per render). */
function useObjectUrl(file: File, enabled: boolean) {
	const [url, setUrl] = useState<string | null>(null);
	useEffect(() => {
		if (!enabled) return;
		const objectUrl = URL.createObjectURL(file);
		// The URL's lifetime must be tied to this effect so it is revoked on cleanup.
		// eslint-disable-next-line react-hooks/set-state-in-effect
		setUrl(objectUrl);
		return () => URL.revokeObjectURL(objectUrl);
	}, [file, enabled]);
	return url;
}

interface PreviewProps {
	item: QueuedAttachment;
	onRemove: (id: string) => void;
	onRetry: (id: string) => void;
}

/** Remove button shared by every preview. */
const RemoveButton = ({ onClick, className }: { onClick: () => void; className?: string }) => {
	const { t } = useTranslation();
	return (
		<button
			type="button"
			onClick={onClick}
			aria-label={t('composer.remove_file')}
			className={cn(
				'z-20 flex h-6 w-6 items-center justify-center rounded-full bg-overlay/70 text-overlay-foreground backdrop-blur transition hover:bg-destructive hover:text-destructive-foreground',
				className,
			)}
		>
			<IconClose size={13} />
		</button>
	);
};

/** Red overlay with a retry button for a file that failed to send. */
const FailedRow = ({ item, onRemove, onRetry }: PreviewProps) => {
	const { t } = useTranslation();
	return (
		<div className="flex w-full max-w-[320px] items-center gap-3 rounded-xl border border-destructive/40 bg-destructive/10 p-2.5" data-testid="attachment-failed">
			<IconAlertCircle size={18} className="shrink-0 text-destructive" />
			<div className="min-w-0 flex-1">
				<bdi dir="auto" className="block truncate text-[13px] font-medium text-foreground">{item.file.name}</bdi>
				<span className="block truncate text-[11px] text-destructive">{item.error || t('composer.retry_hint')}</span>
			</div>
			<button type="button" onClick={() => onRetry(item.id)} className="rounded-md px-2 py-1 text-xs font-semibold text-destructive hover:underline">
				{t('composer.retry')}
			</button>
			<button type="button" onClick={() => onRemove(item.id)} aria-label={t('composer.remove_file')} className="text-muted-foreground hover:text-foreground">
				<IconClose size={14} />
			</button>
		</div>
	);
};

/** A picture waiting to be sent: a real thumbnail at its own aspect ratio. */
const ImageTile = ({ item, onRemove }: PreviewProps) => {
	const { t } = useTranslation();
	const url = useObjectUrl(item.file, true);
	return (
		<div className="group relative h-28 shrink-0 overflow-hidden rounded-xl bg-muted" data-testid="attachment-image">
			{url && <img src={url} alt={t('composer.preview_alt')} className="h-full w-auto min-w-[72px] max-w-[220px] object-cover" />}
			<RemoveButton onClick={() => onRemove(item.id)} className="absolute end-1.5 top-1.5 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 [@media(hover:none)]:opacity-100" />
		</div>
	);
};

/** A video waiting to be sent: its first frame as the poster, a play badge and the length. */
const VideoTile = ({ item, onRemove }: PreviewProps) => {
	const url = useObjectUrl(item.file, true);
	const [length, setLength] = useState<number | null>(null);
	return (
		<div className="group relative h-28 shrink-0 overflow-hidden rounded-xl bg-muted" data-testid="attachment-video">
			{url && (
				<video
					src={`${url}#t=0.1`}
					preload="metadata"
					muted
					playsInline
					onLoadedMetadata={(e) => setLength(Number.isFinite(e.currentTarget.duration) ? e.currentTarget.duration : 0)}
					className="pointer-events-none h-full w-auto min-w-[96px] max-w-[220px] object-cover"
				/>
			)}
			<span className="pointer-events-none absolute inset-0 flex items-center justify-center">
				<span className="flex h-9 w-9 items-center justify-center rounded-full bg-overlay/60 text-overlay-foreground backdrop-blur-sm">
					<IconPlay size={16} fill="currentColor" className="rtl:-scale-x-100" />
				</span>
			</span>
			{length !== null && Number.isFinite(length) && (
				<span className="pointer-events-none absolute bottom-1.5 start-1.5 rounded bg-overlay/70 px-1.5 py-0.5 text-[10px] font-medium tabular-nums text-overlay-foreground">
					<bdi dir="ltr">{formatDuration(length)}</bdi>
				</span>
			)}
			<RemoveButton onClick={() => onRemove(item.id)} className="absolute end-1.5 top-1.5 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 [@media(hover:none)]:opacity-100" />
		</div>
	);
};

/** Any other file: a type-coloured document icon with its extension, the name, size and date. */
const DocumentRow = ({ item, onRemove }: PreviewProps) => {
	const date = item.file.lastModified ? new Date(item.file.lastModified).toLocaleDateString() : '';
	return (
		<div className="relative flex w-full max-w-[320px] items-center gap-3 rounded-xl border border-border bg-secondary p-2.5 pe-9" data-testid="attachment-document">
			<FileTypeIcon name={item.file.name} type={item.file.type} size={36} />
			<div className="min-w-0 flex-1">
				<bdi dir="auto" className="block truncate text-[13px] font-medium text-foreground" title={item.file.name}>{item.file.name}</bdi>
				<span className="block truncate text-[11px] text-muted-foreground">
					<bdi dir="ltr">{formatBytes(item.file.size)}{date ? ` · ${date}` : ''}</bdi>
				</span>
			</div>
			<RemoveButton onClick={() => onRemove(item.id)} className="absolute end-2 top-2" />
		</div>
	);
};

/** Audio waiting to be sent: the inline player. */
const AudioRow = ({ item, onRemove }: PreviewProps) => {
	const url = useObjectUrl(item.file, true);
	return (
		<div className="relative w-full max-w-[320px]">
			{url && <AudioAttachmentCard file={item.file} url={url} />}
			<RemoveButton onClick={() => onRemove(item.id)} className="absolute -end-1.5 -top-1.5" />
		</div>
	);
};

/** What a file shows while it is encrypting, uploading or has just finished: the upload card or pill. */
const BusyPreview = ({ item, isImage }: { item: QueuedAttachment; isImage: boolean }) => {
	const url = useObjectUrl(item.file, isImage);
	// The card stays invisible (but keeps its size, so nothing moves later) until its picture has a first frame: never an empty card.
	const [ready, setReady] = useState(false);
	if (isImage) {
		return (
			<div
				className={cn(
					'min-h-[218px] w-[300px] min-w-[280px] max-w-full shrink-0 rounded-2xl bg-popover p-2.5 shadow-sm ring-1 ring-border/50 transition-opacity duration-150 motion-reduce:transition-none',
					url && ready ? 'opacity-100' : 'opacity-0',
				)}
				aria-hidden={url && ready ? undefined : true}
			>
				{url && (
				<ImageUploadPanel
					compact
					onReady={() => setReady(true)}
					upload={{
						previewUrl: url,
						name: item.file.name,
						size: item.file.size,
						progress: item.progress,
						status: item.status === 'done' ? 'done' : item.status === 'encrypting' ? 'encrypting' : 'uploading',
					}}
				/>
				)}
			</div>
		);
	}
	const phase: PillPhase = item.status === 'done' ? 'done' : 'uploading';
	return (
		<div className="w-[300px] max-w-full shrink-0 pt-6">
			<FileDropPill
				compact
				phase={phase}
				fileName={item.file.name}
				kind={fileKind(item.file.name, item.file.type)}
				progress={item.status === 'encrypting' ? 0 : item.progress}
			/>
		</div>
	);
};

const AttachmentPreview = (props: PreviewProps) => {
	const { item } = props;
	const kind = item.asDocument ? 'other' : fileKind(item.file.name, item.file.type);
	const busy = item.status === 'encrypting' || item.status === 'uploading' || item.status === 'done';
	if (item.status === 'failed') return <FailedRow {...props} />;
	if (busy) return <BusyPreview item={item} isImage={kind === 'image'} />;
	if (item.asDocument && kind !== 'audio') return <DocumentRow {...props} />;
	if (kind === 'image') return <ImageTile {...props} />;
	if (kind === 'video') return <VideoTile {...props} />;
	if (kind === 'audio') return <AudioRow {...props} />;
	return <DocumentRow {...props} />;
};

/**
 * The composer's strip of files waiting to be sent: thumbnails at their own aspect ratio (several pictures wrap into
 * a grid), video posters with a duration, an inline player for audio and a typed document icon for everything else.
 * While a file is being sent it turns into the upload card (pictures) or pill (other files).
 */
export const AttachmentPreviews = ({
	items,
	onRemove,
	onRetry,
}: {
	items: QueuedAttachment[];
	onRemove: (id: string) => void;
	onRetry: (id: string) => void;
}) => {
	// When the last file goes (a picture is removed the moment it is sent) the strip folds up over a short moment instead of
	// vanishing, so the feed above grows smoothly and the message that replaced the card does not jump.
	const open = items.length > 0;
	// The last non-empty list is kept for the fold-up; `gone` flips after it has played.
	const [snapshot, setSnapshot] = useState(items);
	const [gone, setGone] = useState(!open);
	if (open && snapshot !== items) setSnapshot(items);
	if (open && gone) setGone(false);
	useEffect(() => {
		if (open) return;
		const timer = setTimeout(() => setGone(true), 220);
		return () => clearTimeout(timer);
	}, [open]);
	const shown = open ? items : snapshot;
	if (gone || shown.length === 0) return null;
	return (
		<div
			className={cn(
				'grid transition-[grid-template-rows,opacity] duration-200 ease-out motion-reduce:transition-none',
				open ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0',
			)}
		>
			<div className="min-h-0 overflow-hidden">
				<div className="flex max-h-[46vh] flex-wrap items-start gap-2.5 overflow-y-auto border-b border-border p-3" data-testid="attachment-previews">
					{shown.map((item) => (
						<AttachmentPreview key={item.id} item={item} onRemove={onRemove} onRetry={onRetry} />
					))}
				</div>
			</div>
		</div>
	);
};
