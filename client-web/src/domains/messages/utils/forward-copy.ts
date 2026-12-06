import type { Message } from '@/types/api';
import { decryptMessage, wsSendMessage, getChannelKey, base64ToBytes } from '@/ws';
import { apiGetFile } from '@/api/client';
import { decryptAndDecompressFile } from '@/utils/file';
import { encryptAndUploadFile } from '@/domains/files/utils/upload-encrypted-file';
import { hasTextBody } from './message-types';

/** A message as the chat list holds it: the decrypted text is cached on it once known. */
export type CopyableMessage = Message & { text?: string };

/** Decrypts a message to its plain body (text, or the JSON of a file / sticker / invite); throws when that fails. */
export async function readMessageBody(message: CopyableMessage): Promise<string> {
	let contentText = message.text;
	if (!contentText || contentText === '[encrypted]') {
		contentText = await decryptMessage(message);
	}
	if (!contentText || contentText === '[decryption failed]') {
		throw new Error('Could not decrypt message');
	}
	return contentText;
}

/** Options of {@link copyMessageToChannel}. */
export interface CopyOptions {
	/** Replaces the body of a text message (e.g. with an attribution header prepended). Ignored for other types. */
	textOverride?: (original: string) => string;
}

/**
 * Re-sends one message to a chat as a new message of the same type: text, stickers and invites are re-encrypted
 * with the target's key, and files, voice notes and video messages are downloaded, decrypted with the source key
 * and encrypted + uploaded again with the target's key. Shared by Forward and Save.
 *
 * @param message - The message to copy.
 * @param targetIds - Chats that receive the copy.
 */
export async function copyMessageToChannels(
	message: CopyableMessage,
	targetIds: string[],
	options: CopyOptions = {},
): Promise<void> {
	const sourceKey = getChannelKey(message.channel_id);
	if (!sourceKey) throw new Error('Source channel key not found');

	const contentText = await readMessageBody(message);

	if (hasTextBody(message.type)) {
		const body = message.type === 'text' && options.textOverride ? options.textOverride(contentText) : contentText;
		for (const targetId of targetIds) {
			await wsSendMessage(targetId, body, message.type);
		}
		return;
	}

	if (message.type === 'file' || message.type === 'voice' || message.type === 'video') {
		const meta = JSON.parse(contentText) as {
			file_id: string;
			name?: string;
			mime: string;
			nonce: string;
			duration?: number;
			as_document?: boolean;
		};
		// Audio is stored uncompressed (voice notes and audio files alike); everything else is zstd-compressed.
		const isAudio = meta.mime.startsWith('audio/') || message.type === 'voice';

		const encryptedBuffer = await apiGetFile(meta.file_id, undefined);
		const plain = await decryptAndDecompressFile(
			new Uint8Array(encryptedBuffer),
			base64ToBytes(meta.nonce),
			sourceKey,
			isAudio,
		);
		const copy = new File([plain as BlobPart], meta.name || 'file', { type: meta.mime });

		for (const targetId of targetIds) {
			const targetKey = getChannelKey(targetId);
			if (!targetKey) throw new Error(`No key for channel ${targetId}`);

			// The same path normal sends take, so thumbnails, waveforms and the local cache come out the same.
			const uploaded = await encryptAndUploadFile({
				file: copy,
				channelKey: targetKey,
				channelId: targetId,
				asDocument: meta.as_document,
				isVideoMessage: message.type === 'video' ? true : undefined,
			});
			const payload = uploaded.metadata({
				duration: meta.duration,
				processingStatus: message.type === 'video' ? 'processing' : undefined,
			});
			await wsSendMessage(targetId, payload, message.type, isAudio ? 'none' : 'zstd');
		}
	}
}

/** Single-target form of {@link copyMessageToChannels}. */
export function copyMessageToChannel(
	message: CopyableMessage,
	targetChannelId: string,
	options: CopyOptions = {},
): Promise<void> {
	return copyMessageToChannels(message, [targetChannelId], options);
}
