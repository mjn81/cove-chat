import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { encryptAndUploadFile } from '@/domains/files/utils/upload-encrypted-file';
import { cleanDuration, readMediaInfo } from '@/domains/uploads/utils/media-info';
import { useVideoLimits } from '@/domains/recording/hooks/use-video-limits';
import { DEFAULT_MAX_VIDEO_SECONDS } from '@/domains/recording/utils/video-recording';
import { useAppStore } from '@/store/store';
import { playNotificationSound } from '@/utils/notifications';
import { logger } from '@/utils/logger';
import { wsSendMessage } from '@/ws';
import type { Channel, Message } from '@/types/api';


/**
 * The length to use for a video message. A recorder's own elapsed time wins, because clips
 * recorded in the browser (WebM) have no length in their header and the file reports Infinity.
 * Otherwise the file is read; undefined means the length could not be found.
 */
export async function resolveVideoDuration(
	file: Blob,
	knownSeconds?: number,
	read: (file: Blob) => Promise<number | undefined> = async (f) => (await readMediaInfo(f, 'video')).duration,
): Promise<number | undefined> {
	return cleanDuration(knownSeconds) ?? cleanDuration(await read(file));
}

/**
 * Whether a video is longer than the limit; an unknown length never blocks (the server enforces it).
 *
 * @param maxSeconds - The server's limit (see `useVideoLimits`); 60 s when not given.
 */
export function isVideoTooLong(seconds: number | undefined, maxSeconds: number = DEFAULT_MAX_VIDEO_SECONDS): boolean {
	return seconds !== undefined && Math.round(seconds) > maxSeconds;
}

interface UseSendMediaArgs {
	channel: Channel;
	channelKey: Uint8Array;
	replyTo?: (Message & { text?: string }) | null;
	onCancelReply?: () => void;
	/** Shows a message in the composer's error banner. */
	onError: (message: string) => void;
	/** Puts a file in the attachment queue so the user can retry it. */
	onQueueFile: (file: File) => void;
	setSending: (sending: boolean) => void;
}

/**
 * Sends voice and video messages straight from the recorders. On a failure
 * voice recordings are kept in the attachment queue so nothing is lost.
 */
export function useSendMedia({
	channel,
	channelKey,
	replyTo,
	onCancelReply,
	onError,
	onQueueFile,
	setSending,
}: UseSendMediaArgs) {
	const { t } = useTranslation();
	const videoLimits = useVideoLimits();

	const sendVoice = useCallback(
		async (voiceFile: File, voiceDuration?: number) => {
			try {
				const uploaded = await encryptAndUploadFile({ file: voiceFile, channelKey, channelId: channel.id });
				const payload = uploaded.metadata({
					name: voiceFile.name,
					duration: cleanDuration(voiceDuration) === undefined ? undefined : Math.round(voiceDuration as number),
				});

				if (useAppStore.getState().wsState !== 'connected') {
					onError(t('composer.errors.voice_not_connected'));
					onQueueFile(voiceFile);
					return;
				}

				await wsSendMessage(channel.id, payload, 'voice', 'none', replyTo?.id);
				playNotificationSound('message');
				if (replyTo) onCancelReply?.();
			} catch (err) {
				logger.error('Failed to send direct voice message', { error: String(err) });
				onError(t('composer.errors.voice_failed'));
				onQueueFile(voiceFile);
			}
		},
		[channel.id, channelKey, replyTo, onCancelReply, onError, onQueueFile, t],
	);

	const sendVideo = useCallback(
		async (videoFile: File, recordedSeconds?: number) => {
			if (videoFile.size > videoLimits.maxBytes) {
				toast.error(t('errors.video_too_large', { size: videoLimits.maxMB }));
				return;
			}

			try {
				const duration = await resolveVideoDuration(videoFile, recordedSeconds);
				if (duration !== undefined && isVideoTooLong(duration, videoLimits.maxSeconds)) {
					toast.error(
						t('errors.video_too_long', { max: videoLimits.maxSeconds, duration: Math.round(duration) }),
					);
					return;
				}

				setSending(true);
				const uploaded = await encryptAndUploadFile({
					file: videoFile,
					channelKey,
					channelId: channel.id,
					isVideoMessage: true,
				});
				const payload = uploaded.metadata({
					name: videoFile.name,
					duration: duration === undefined ? undefined : Math.round(duration),
					processingStatus: 'processing',
				});

				if (useAppStore.getState().wsState !== 'connected') {
					onError(t('composer.errors.video_not_connected'));
					return;
				}

				await wsSendMessage(channel.id, payload, 'video', 'none', replyTo?.id);
				playNotificationSound('message');
				if (replyTo) onCancelReply?.();
			} catch (err) {
				logger.error('Failed to send video message', { error: String(err) });
				onError(err instanceof Error && err.message ? err.message : t('composer.errors.video_failed'));
			} finally {
				setSending(false);
			}
		},
		[channel.id, channelKey, replyTo, onCancelReply, onError, setSending, t, videoLimits],
	);

	return { sendVoice, sendVideo };
}
