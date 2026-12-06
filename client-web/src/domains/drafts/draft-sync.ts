import { apiDeleteDraft, apiListDrafts, apiPutDraft, type DraftItem } from '@/api/client';
import { useComposerDrafts } from '@/domains/messages/store/composer-drafts.store';
import { useCryptoStore } from '@/store/crypto.slice';
import { bytesToBase64, decryptText, encryptBody, getChannelKey } from '@/ws';
import { logger } from '@/utils/logger';
import { DraftSyncer, shouldDropForRemoteDelete, shouldTakeRemoteDraft } from './utils/drafts';

/**
 * The runtime side of synced drafts: sends the local draft to the server (debounced), takes the ones other devices
 * send, and loads them all when the socket connects. The text is encrypted with the chat key, like a message, so the
 * server only ever holds ciphertext. See utils/drafts.ts for the rules.
 */

/** A `draft_update` event: the user's own draft of a chat changed on one of their devices (or here: it is echoed). */
export interface DraftUpdate {
	action: 'put' | 'delete';
	channel_id: string;
	item?: DraftItem;
}

/** The chat whose composer is on screen, and the reply it is answering (sent along with the draft). */
let mountedChannel: string | null = null;
const replyIds = new Map<string, string | undefined>();
/** Chats the server is known to hold a draft of. */
const onServer = new Set<string>();
/** Remote drafts that could not be decrypted yet because the chat key had not arrived. */
const waitingForKey = new Map<string, DraftItem>();
/**
 * What another device sent while the user was typing here: not applied then, but looked at again once the composer
 * loses focus and its own changes are saved, so the newest text is not lost for the rest of the session.
 */
const deferred = new Map<string, { put: DraftItem } | { deleteAt: number }>();

/** Whether the composer of this chat has the keyboard focus (the only case where remote text must never replace what is typed). */
function composerFocused(channelId: string): boolean {
	if (mountedChannel !== channelId || typeof document === 'undefined') return false;
	return document.activeElement?.closest('[data-chat-input]') != null;
}

async function pushDraft(channelId: string): Promise<void> {
	const draft = useComposerDrafts.getState().drafts[channelId];
	const text = draft?.text ?? '';
	if (text.trim() === '') {
		if (onServer.delete(channelId) || draft === undefined) await apiDeleteDraft(channelId);
		return;
	}
	if (!getChannelKey(channelId)) return; // never send a draft unencrypted
	const { ciphertext, nonce } = await encryptBody(channelId, text);
	const res = await apiPutDraft(channelId, {
		ciphertext: bytesToBase64(ciphertext),
		nonce: bytesToBase64(nonce),
		reply_to_id: replyIds.get(channelId),
		updated_at: new Date(draft.updatedAt).toISOString(),
	});
	onServer.add(channelId);
	// The server kept a newer draft than ours: it arrives as an event too, and is taken by the same rule.
	if (!res.applied) void applyRemotePut(res.item);
}

const syncer = new DraftSyncer((channelId) =>
	pushDraft(channelId)
		.catch((err) => {
			logger.warn('Could not sync the draft', { error: String(err) });
		})
		// After the syncer has marked the chat clean again (the request is still counted while this runs).
		.finally(() => void setTimeout(() => reconsiderDeferred(channelId), 0)),
);

/** The user changed the text of a chat's composer. */
export function touchDraft(channelId: string): void {
	syncer.touch(channelId);
}

/** Sends a chat's pending draft change now (chat switch, page hide). */
export function flushDraft(channelId: string): Promise<void> {
	return syncer.flush(channelId);
}

/** The composer lost focus: sends its pending change, then takes what another device sent meanwhile. */
export async function blurDraft(channelId: string): Promise<void> {
	await syncer.flush(channelId);
	// Focus has moved on by the next tick (document.activeElement is only settled after the focusout event).
	setTimeout(() => reconsiderDeferred(channelId), 0);
}

/** Looks again at a remote change that was held back while the user typed, when the composer is idle now. */
function reconsiderDeferred(channelId: string): void {
	const held = deferred.get(channelId);
	if (!held || composerFocused(channelId) || syncer.isDirty(channelId)) return;
	deferred.delete(channelId);
	if ('put' in held) {
		void applyRemotePut(held.put);
	} else if ((useComposerDrafts.getState().drafts[channelId]?.updatedAt ?? 0) <= held.deleteAt) {
		applyRemoteDelete(channelId); // nothing typed since the deletion: the text is stale
	}
}

/**
 * A message (or a scheduled one) was made from the draft and the box emptied. Sending a message removes the draft on
 * the server by itself, so a request is only needed when a save is still waiting or on its way: it must not land after
 * the message and bring the draft back, so the deletion is queued behind it.
 */
export function draftSent(channelId: string): Promise<void> {
	if (!syncer.isDirty(channelId)) {
		onServer.delete(channelId);
		return Promise.resolve();
	}
	onServer.delete(channelId);
	return syncer.force(channelId);
}

export function flushAllDrafts(): Promise<void> {
	return syncer.flushAll();
}

/** The composer of a chat appeared; returns what to call when it goes. */
export function mountComposer(channelId: string): () => void {
	mountedChannel = channelId;
	const waiting = waitingForKey.get(channelId);
	if (waiting) void applyRemotePut(waiting);
	return () => {
		if (mountedChannel === channelId) mountedChannel = null;
		void syncer.flush(channelId);
	};
}

export function setDraftReply(channelId: string, replyToId: string | undefined): void {
	if (replyToId) replyIds.set(channelId, replyToId);
	else replyIds.delete(channelId);
}

/** Takes a draft another device saved, unless the user is typing here or has something newer. */
export async function applyRemotePut(item: DraftItem): Promise<void> {
	const channelId = item.channel_id;
	if (!getChannelKey(channelId)) {
		waitingForKey.set(channelId, item);
		return;
	}
	const text = await decryptText(channelId, item.ciphertext, item.nonce);
	if (text === '[encrypted]' || text === '[decryption failed]') {
		waitingForKey.delete(channelId); // written with a key this chat no longer has: unusable
		return;
	}
	waitingForKey.delete(channelId);
	onServer.add(channelId);
	const local = useComposerDrafts.getState().drafts[channelId];
	const at = Date.parse(item.updated_at);
	const ctx = { focused: composerFocused(channelId), dirty: syncer.isDirty(channelId), localUpdatedAt: local?.updatedAt ?? 0 };
	if (Number.isNaN(at)) return;
	if (shouldTakeRemoteDraft(ctx, at)) {
		deferred.delete(channelId);
		if (text !== (local?.text ?? '')) useComposerDrafts.getState().applyRemote(channelId, text, at);
	} else if ((ctx.focused || ctx.dirty) && at > ctx.localUpdatedAt) {
		deferred.set(channelId, { put: item });
	}
}

/** Another device removed its draft (sent the message, or emptied the box). */
export function applyRemoteDelete(channelId: string): void {
	onServer.delete(channelId);
	waitingForKey.delete(channelId);
	deferred.delete(channelId);
	const local = useComposerDrafts.getState().drafts[channelId];
	if (!local || local.text === '') return;
	if (shouldDropForRemoteDelete({ focused: composerFocused(channelId), dirty: syncer.isDirty(channelId) })) {
		useComposerDrafts.getState().applyRemote(channelId, '', Date.now());
	} else {
		deferred.set(channelId, { deleteAt: Date.now() });
	}
}

/** Handles the `draft_update` event. */
export function handleDraftUpdate(update: DraftUpdate): void {
	if (!update?.channel_id) return;
	if (update.action === 'put' && update.item) void applyRemotePut({ ...update.item, channel_id: update.channel_id });
	else if (update.action === 'delete') applyRemoteDelete(update.channel_id);
}

/** Loads the drafts from the server (when the socket connects, and again after a reconnect, which catches up with what changed meanwhile). */
export async function loadDrafts(): Promise<void> {
	let items: DraftItem[];
	try {
		items = await apiListDrafts();
	} catch {
		return; // offline or an older server without drafts: the next connect retries
	}
	const present = new Set(items.map((i) => i.channel_id));
	// A draft this device knew the server had, now gone: it was sent or deleted elsewhere while we were away.
	for (const id of [...onServer]) if (!present.has(id)) applyRemoteDelete(id);
	await Promise.all(items.map((i) => applyRemotePut(i)));
}

/** Retries the drafts that were waiting for a chat key when keys arrive. */
useCryptoStore.subscribe((state, prev) => {
	if (state.channelKeys === prev.channelKeys || waitingForKey.size === 0) return;
	for (const item of [...waitingForKey.values()]) if (state.channelKeys.has(item.channel_id)) void applyRemotePut(item);
});

/** Forgets every draft and pending request (logout): nothing typed in one account may show in the next. */
export function resetDrafts(): void {
	syncer.reset();
	onServer.clear();
	waitingForKey.clear();
	deferred.clear();
	replyIds.clear();
	mountedChannel = null;
	useComposerDrafts.setState({ drafts: {} });
}
