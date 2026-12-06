import type { Message } from '@/types/api';

/**
 * The message ArrowUp in an empty composer edits: the user's most recent text message in the chat. The feed's
 * array is newest first (it is rendered in a flex-col-reverse list), so the first match is the latest one.
 * Messages still being sent or that failed have no real id yet and are skipped.
 *
 * @param messages - The chat's messages, newest first.
 * @param userId - The signed-in user.
 * @returns The message to edit, or `undefined` when the user has no editable message here.
 */
export function findLastEditableMessage<T extends Pick<Message, 'sender_id' | 'type' | 'pending'>>(
	messages: readonly T[],
	userId: string | undefined,
): T | undefined {
	if (!userId) return undefined;
	return messages.find((m) => m.sender_id === userId && m.type === 'text' && !m.pending);
}
