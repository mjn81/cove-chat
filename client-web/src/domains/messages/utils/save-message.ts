import type { Channel } from '@/types/api';
import { getChannelKey, wsSendMessage } from '@/ws';
import { getChannelDisplayName, isDirectMessage, isSavedChannel } from '@/utils/channel';
import { copyMessageToChannel, readMessageBody, type CopyableMessage } from './forward-copy';
import { buildSavedAttribution } from './saved-attribution';

/** The label of where a saved message came from: `#name` for a named channel, the person's name for a chat. */
export function savedSourceLabel(source: Channel, currentUserId: string): string {
	const name = getChannelDisplayName(source, currentUserId);
	return isDirectMessage(source) || !source.name?.trim() ? name : `#${name}`;
}

/** Resolves once the chat's key is known (it arrives over the socket right after the chat is created). */
export async function waitForChannelKey(channelId: string, timeoutMs = 8000): Promise<void> {
	const started = Date.now();
	while (!getChannelKey(channelId)) {
		if (Date.now() - started > timeoutMs) throw new Error(`No key for channel ${channelId}`);
		await new Promise((r) => setTimeout(r, 100));
	}
}

interface SaveArgs {
	message: CopyableMessage;
	/** The chat the message is in. */
	source: Channel;
	/** The Saved Messages chat to copy into. */
	saved: Channel;
	currentUserId: string;
	/** The localized "Saved from". */
	label: string;
}

/**
 * Whether a message can be saved: not already in Saved Messages, not a still-undecryptable placeholder, and not a
 * poll (a copy would lose the poll's settings and votes, so a poll is never copied).
 */
export function canSaveMessage(message: CopyableMessage, source: Channel | undefined): boolean {
	if (!source || isSavedChannel(source)) return false;
	if (message.type === 'poll') return false;
	return message.text !== '[decryption failed]';
}

/**
 * Copies a message into Saved Messages with an attribution header. A text message becomes ONE message (header
 * line, newline, original text); every other type first sends the header as a plain text message, then the copy.
 */
export async function saveMessageToSaved({ message, source, saved, currentUserId, label }: SaveArgs): Promise<void> {
	await waitForChannelKey(saved.id);
	// Fail before sending anything when the message cannot be read.
	await readMessageBody(message);

	const header = buildSavedAttribution({
		sourceLabel: savedSourceLabel(source, currentUserId),
		sentAt: message.sent_at,
		label,
	});

	if (message.type === 'text') {
		await copyMessageToChannel(message, saved.id, { textOverride: (original) => `${header}\n${original}` });
		return;
	}
	await wsSendMessage(saved.id, header, 'text');
	await copyMessageToChannel(message, saved.id);
}
