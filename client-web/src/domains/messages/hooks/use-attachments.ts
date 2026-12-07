import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';

import { encryptAndUploadFile } from '@/domains/files/utils/upload-encrypted-file';
import { useAppStore } from '@/store/store';
import { playNotificationSound } from '@/utils/notifications';
import { logger } from '@/utils/logger';
import { wsSendMessage } from '@/ws';
import { useComposerDrafts } from '../store/composer-drafts.store';
import { isAudioFile, fileKind } from '@/domains/uploads/utils/file-kind';
import { ID3_READ_BYTES, parseId3 } from '@/domains/uploads/utils/id3';
import { readMediaInfo } from '@/domains/uploads/utils/media-info';

/** How long a finished file stays in the strip so its "Uploaded" animation can play. */
const DONE_LINGER_MS = 2600;

export type AttachmentStatus = 'idle' | 'encrypting' | 'uploading' | 'done' | 'failed';

/** Stable empty queue, so the store selector does not return a new array on every render. */
const NO_FILES: QueuedAttachment[] = [];

/** A file waiting in the composer, with its upload progress. */
export interface QueuedAttachment {
	file: File;
	id: string;
	status: AttachmentStatus;
	/** 0-100. */
	progress: number;
	/** Send as a plain document even if it is an image. */
	asDocument?: boolean;
	error?: string;
}

/** Length (audio, video) and ID3 title and artist (audio) to send along, so the message can show them. Best effort. */
async function describeMedia(file: File, asDocument?: boolean): Promise<{ duration?: number; title?: string; artist?: string }> {
	if (asDocument && !isAudioFile(file)) return {};
	try {
		if (isAudioFile(file)) {
			const [info, head] = await Promise.all([
				readMediaInfo(file, 'audio'),
				file.slice(0, ID3_READ_BYTES).arrayBuffer(),
			]);
			const tags = parseId3(new Uint8Array(head));
			return { duration: info.duration, title: tags.title, artist: tags.artist };
		}
		if (fileKind(file.name, file.type) === 'video') return { duration: (await readMediaInfo(file, 'video')).duration };
	} catch {
		// metadata is optional
	}
	return {};
}

/**
 * The composer's attachment queue: add/remove files, send them one by one
 * (each fails independently so one bad upload does not swallow the batch),
 * and keep failed ones around for retry.
 *
 * The queue is kept per chat in `useComposerDrafts`, not in component state, so it survives the composer being
 * remounted when the layout switches between phone and desktop.
 *
 * @param channelId - The chat the composer belongs to.
 */
export function useAttachments(channelId: string) {
	const { t } = useTranslation();
	const files = useComposerDrafts((s) => s.drafts[channelId]?.files ?? NO_FILES);
	const setDraftFiles = useComposerDrafts((s) => s.setFiles);
	const setFiles = useCallback(
		(update: (prev: QueuedAttachment[]) => QueuedAttachment[]) => setDraftFiles(channelId, update),
		[channelId, setDraftFiles],
	);

	const update = useCallback(
		(id: string, status: AttachmentStatus, progress = 0, error?: string) =>
			setFiles((prev) => prev.map((f) => (f.id === id ? { ...f, status, progress, error } : f))),
		[setFiles],
	);

	const add = useCallback((newFiles: File[], asDocument = false) => {
		setFiles((prev) => [
			...prev,
			...newFiles.map((file) => ({
				file,
				id: Math.random().toString(36).substring(7),
				status: 'idle' as const,
				progress: 0,
				asDocument,
			})),
		]);
	}, [setFiles]);

	const remove = useCallback((id: string) => setFiles((prev) => prev.filter((f) => f.id !== id)), [setFiles]);

	/** Resets a failed file so the next send picks it up again. */
	const reset = useCallback((id: string) => update(id, 'idle', 0, undefined), [update]);

	/**
	 * Sends every queued file to the channel, then drops the successful ones.
	 *
	 * @param channelId - Destination channel.
	 * @param channelKey - Channel key used for client-side encryption.
	 */
	const sendAll = useCallback(
		async (channelId: string, channelKey: Uint8Array) => {
			for (const f of files) {
				if (f.status === 'done') continue;
				try {
					const uploaded = await encryptAndUploadFile({
						file: f.file,
						channelKey,
						channelId,
						asDocument: f.asDocument,
						onStage: (stage) => update(f.id, stage, stage === 'encrypting' ? 30 : 0),
						onProgress: (percent) => update(f.id, 'uploading', percent),
					});

					if (useAppStore.getState().wsState !== 'connected') {
						update(f.id, 'failed', 100, t('composer.errors.not_connected_retry'));
						continue;
					}

					await wsSendMessage(channelId, uploaded.metadata(await describeMedia(f.file, f.asDocument)), 'file', 'zstd');
					// The sent picture is now in the feed. A picture's card goes at once, so the chat never shows the same image twice
					// (a card below the message); other files keep their compact "Uploaded" pill for a moment.
					if (!f.asDocument && fileKind(f.file.name, f.file.type) === 'image') {
						setFiles((prev) => prev.filter((x) => x.id !== f.id));
					} else {
						update(f.id, 'done', 100);
					}
					playNotificationSound('file-upload');
				} catch (err) {
					logger.error('Failed to send file', { error: String(err) });
					update(f.id, 'failed', 0, err instanceof Error ? err.message : t('composer.errors.file_failed'));
				}
			}

			// Finished files leave once their "Uploaded" state has been seen; failed ones stay for retry.
			setTimeout(() => setFiles((prev) => prev.filter((f) => f.status !== 'done')), DONE_LINGER_MS);
		},
		[files, update, setFiles, t],
	);

	return { files, add, remove, reset, sendAll };
}
