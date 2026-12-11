import React from 'react';
import { IconDownload, IconLoader, IconPause, IconPlay } from '@cove-suite/icons';
import { voicePlayer } from '@/lib/voicePlayer';
import { useVoicePlayer } from '@/hooks/useVoicePlayer';
import { useTranslation } from 'react-i18next';
import { audioDisplayTitle } from '@/domains/uploads/utils/id3';
import { formatBytes } from '@/domains/uploads/utils/upload-format';
import { useBubble, useClaimBubble } from '@/domains/messages/components/bubble-context';
import { placeholderWaveform } from '@/domains/messages/utils/placeholder-waveform';

interface FileMetadata {
	file_id: string;
	name?: string;
	mime: string;
	size: number;
	duration?: number;
	nonce: string;
	thumb_ciphertext?: string;
	thumb_nonce?: string;
	title?: string;
	artist?: string;
}

interface VoiceBubbleProps {
	meta: FileMetadata;
	channelId: string;
	waveform: number[] | null;
	handleDownload: () => void;
	/** A recorded voice note; anything else is an audio file and also shows its title and size. */
	isVoiceNote?: boolean;
}

export const VoiceBubble: React.FC<VoiceBubbleProps> = ({
	meta,
	channelId,
	waveform,
	handleDownload,
	isVoiceNote = true,
}) => {
		const { t } = useTranslation();
	const { track, isPlaying, isLoading, currentTime, duration } =
		useVoicePlayer();

	const isActive = track?.fileId === meta.file_id;
	const thisPlaying = isActive && isPlaying;
	const thisLoading = isActive && isLoading;
	const progress = isActive && duration > 0 ? currentTime / duration : 0;

	const formatTime = (s: number) => {
		if (!isFinite(s) || isNaN(s)) return '0:00';
		return `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
	};

	const handleClick = (e: React.MouseEvent) => {
		e.stopPropagation();

		if (isActive) {
			// Same track: toggle pause/resume
			voicePlayer.togglePlay();
		} else {
			// Different track: load and play
			voicePlayer.play({
				fileId: meta.file_id,
				channelId,
				mime: meta.mime,
				nonce: meta.nonce,
				waveform,
				label: meta.name,
			});
		}
	};

	const displayDuration =
		isActive && duration > 0 ? duration : meta.duration || 0;

	const bubble = useBubble();
	useClaimBubble(bubble, 'inline');
	if (bubble) {
		const bars = waveform ?? placeholderWaveform(meta.file_id);
		return (
			<div className="flex w-[260px] max-w-full select-none flex-col gap-1" onClick={(e) => e.stopPropagation()} data-testid="voice-bubble">
				<div dir="ltr" className="flex items-center gap-3">
					<button
						onClick={handleClick}
						disabled={thisLoading}
						className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-full transition active:scale-95 ${bubble.own ? 'bg-message-own-foreground text-message-own' : 'bg-primary text-primary-foreground'}`}
					>
						{thisLoading ? <IconLoader size={20} className="animate-spin" /> : thisPlaying ? <IconPause size={20} fill="currentColor" /> : <IconPlay size={20} fill="currentColor" className="ms-0.5" />}
					</button>
					<div className="flex h-8 min-w-0 flex-1 items-center gap-[2px]">
						{bars.map((peak, i) => {
							const played = isActive && progress > i / bars.length;
							return (
								<div
									key={i}
									className={`w-[3px] flex-1 rounded-full transition-colors duration-75 ${played ? (bubble.own ? 'bg-message-own-foreground' : 'bg-link') : 'bg-current opacity-30'}`}
									style={{ height: `${Math.max(15, peak)}%` }}
								/>
							);
						})}
					</div>
				</div>
				<div className="flex items-center gap-2 ps-14 text-[11px] leading-none">
					<span className="font-medium tabular-nums opacity-80">
						<bdi dir="ltr">{formatTime(isActive && currentTime > 0 ? currentTime : displayDuration)}</bdi>
					</span>
					<button onClick={(e) => { e.stopPropagation(); handleDownload(); }} className="opacity-70 transition hover:opacity-100" title={t('chat.download_voice')}>
						<IconDownload size={13} />
					</button>
					<span className="ms-auto flex items-center gap-1 opacity-80">{bubble.time}</span>
				</div>
			</div>
		);
	}

	return (
		<div
			className="flex flex-col select-none"
			onClick={(e) => e.stopPropagation()}
		>
			<div dir="ltr" className="mt-2 flex items-center gap-3 bg-secondary border border-border p-3 rounded-2xl w-full max-w-[320px] shadow-sm hover:bg-secondary transition-colors cursor-default">
				{/* Play / Pause button */}
				<button
					onClick={handleClick}
					disabled={thisLoading}
					className="w-10 h-10 flex items-center justify-center bg-primary text-primary-foreground rounded-full hover:scale-105 transition active:scale-95 shrink-0"
				>
					{thisLoading ? (
						<IconLoader size={20} className="animate-spin" />
					) : thisPlaying ? (
						<IconPause size={20} fill="currentColor" />
					) : (
						<IconPlay size={20} fill="currentColor" />
					)}
				</button>

				{/* Waveform (progress-only, no seek) */}
				<div className="flex flex-col flex-1 min-w-0 gap-1.5">
					{!isVoiceNote && (
						<bdi dir="auto" className="truncate text-[13px] font-medium text-foreground" data-testid="audio-title">
							{audioDisplayTitle({ title: meta.title, artist: meta.artist }, meta.name || t('chat.media.file'))}
						</bdi>
					)}
					<div className="flex items-end gap-[1.5px] h-8 px-1">
						{waveform ? (
							waveform.map((peak, i) => {
								const barProgress = i / waveform.length;
								const isPlayed = isActive && progress > barProgress;
								return (
									<div
										key={i}
										className={`flex-1 rounded-full transition-colors duration-75 ${
											isPlayed ? 'bg-primary' : 'bg-muted-foreground/30'
										}`}
										style={{ height: `${Math.max(15, peak)}%` }}
									/>
								);
							})
						) : (
							<div className="relative h-1.5 w-full self-center overflow-hidden rounded-full bg-muted-foreground/30" data-testid="voice-track">
								<div className="absolute inset-y-0 start-0 rounded-full bg-primary" style={{ width: `${progress * 100}%` }} />
							</div>
						)}
					</div>

					{/* Time + download */}
					<div className="flex justify-between items-center px-0.5">
						<span className="text-[11px] font-medium text-muted-foreground tabular-nums">
							{!isVoiceNote
								? `${formatTime(isActive ? currentTime : 0)} / ${formatTime(displayDuration)}`
								: isActive && currentTime > 0
									? formatTime(currentTime)
									: formatTime(displayDuration)}
							{!isVoiceNote && meta.size > 0 && <bdi dir="ltr"> · {formatBytes(meta.size)}</bdi>}
						</span>
						<button
							onClick={(e) => {
								e.stopPropagation();
								handleDownload();
							}}
							className="text-muted-foreground hover:text-foreground transition p-0.5"
							title={t('chat.download_voice')}
						>
							<IconDownload size={14} />
						</button>
					</div>
				</div>
			</div>
		</div>
	);
};
