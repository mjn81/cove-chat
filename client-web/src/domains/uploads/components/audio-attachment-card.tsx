import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconMusic, IconPause, IconPlay } from '@cove-suite/icons';

import { voicePlayer } from '@/lib/voicePlayer';
import { cn } from '@/lib/utils';
import { audioDisplayTitle, ID3_READ_BYTES, parseId3, type AudioTags } from '../utils/id3';
import { formatBytes, formatDuration } from '../utils/upload-format';

interface Props {
	file: File;
	/** Object URL for the file, made by the caller so it is revoked with the preview. */
	url: string;
	className?: string;
}

/** Reads the ID3 title and artist from the head of the file; other formats simply give none. */
function useAudioTags(file: File): AudioTags {
	const [tags, setTags] = useState<AudioTags>({});
	useEffect(() => {
		let alive = true;
		file
			.slice(0, ID3_READ_BYTES)
			.arrayBuffer()
			.then((buf) => alive && setTags(parseId3(new Uint8Array(buf))))
			.catch(() => {});
		return () => {
			alive = false;
		};
	}, [file]);
	return tags;
}

/**
 * Inline player for an audio file that has not been sent yet: play and pause, a scrubber, current and total time,
 * the title (ID3 title and artist when the file has them, else the file name) and the size. It plays the local file;
 * once sent, the message bubble hands playback to the app's player like any other audio.
 */
export const AudioAttachmentCard = ({ file, url, className }: Props) => {
	const { t } = useTranslation();
	const audio = useRef<HTMLAudioElement>(null);
	const [playing, setPlaying] = useState(false);
	const [time, setTime] = useState(0);
	const [length, setLength] = useState(0);
	const tags = useAudioTags(file);
	const title = audioDisplayTitle(tags, file.name);

	const toggle = useCallback(() => {
		const el = audio.current;
		if (!el) return;
		if (el.paused) {
			// Only one thing should be heard at a time: stop the message player first.
			voicePlayer.pause();
			void el.play().catch(() => setPlaying(false));
		} else el.pause();
	}, []);

	const seekTo = (fraction: number) => {
		const el = audio.current;
		if (el && length > 0) el.currentTime = Math.min(1, Math.max(0, fraction)) * length;
	};
	const progress = length > 0 ? time / length : 0;

	return (
		<div
			data-testid="audio-attachment"
			className={cn('flex w-full max-w-[320px] items-center gap-3 rounded-2xl border border-border bg-secondary p-3 shadow-sm', className)}
		>
			<audio
				ref={audio}
				src={url}
				preload="metadata"
				onPlay={() => setPlaying(true)}
				onPause={() => setPlaying(false)}
				onEnded={() => setPlaying(false)}
				onTimeUpdate={(e) => setTime(e.currentTarget.currentTime)}
				onLoadedMetadata={(e) => setLength(Number.isFinite(e.currentTarget.duration) ? e.currentTarget.duration : 0)}
			/>
			<button
				type="button"
				onClick={toggle}
				aria-label={playing ? t('uploads.pause') : t('uploads.play')}
				className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground transition hover:scale-105 active:scale-95"
			>
				{playing ? <IconPause size={18} fill="currentColor" /> : <IconPlay size={18} fill="currentColor" className="rtl:-scale-x-100" />}
			</button>
			<div className="flex min-w-0 flex-1 flex-col gap-1">
				<div className="flex items-center gap-1.5">
					<IconMusic size={12} className="shrink-0 text-muted-foreground" />
					<span className="truncate text-[13px] font-medium text-foreground" title={title}>
						{title}
					</span>
				</div>
				<div
					role="slider"
					tabIndex={0}
					aria-label={t('uploads.seek')}
					aria-valuemin={0}
					aria-valuemax={Math.round(length)}
					aria-valuenow={Math.round(time)}
					className="group relative h-4 cursor-pointer touch-none"
					onPointerDown={(e) => {
						const r = e.currentTarget.getBoundingClientRect();
						const rtl = getComputedStyle(e.currentTarget).direction === 'rtl';
						const f = (e.clientX - r.left) / r.width;
						seekTo(rtl ? 1 - f : f);
					}}
					onKeyDown={(e) => {
						const el = audio.current;
						if (!el) return;
						if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
							const dir = (e.key === 'ArrowRight' ? 1 : -1) * (getComputedStyle(e.currentTarget).direction === 'rtl' ? -1 : 1);
							el.currentTime = Math.min(length, Math.max(0, el.currentTime + dir * 5));
							e.preventDefault();
						}
					}}
				>
					<div className="absolute inset-x-0 top-1/2 h-1.5 -translate-y-1/2 overflow-hidden rounded-full bg-muted-foreground/25">
						<div className="h-full rounded-full bg-primary" style={{ width: `${progress * 100}%` }} />
					</div>
					<div
						className="absolute top-1/2 h-3 w-3 -translate-y-1/2 rounded-full bg-primary opacity-0 shadow transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100"
						style={{ insetInlineStart: `calc(${progress * 100}% - 6px)` }}
					/>
				</div>
				<div className="flex items-center justify-between text-[11px] tabular-nums text-muted-foreground">
					<bdi dir="ltr">
						{formatDuration(time)} / {formatDuration(length)}
					</bdi>
					<bdi dir="ltr">{formatBytes(file.size)}</bdi>
				</div>
			</div>
		</div>
	);
};
