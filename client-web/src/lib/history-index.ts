import { extractLinks } from './link-extract';
import type { Message, MessageType } from '@/types/api';
import type { Page } from './paging';

/**
 * A searchable, on-device index of one chat's history. Message bodies are only ever ciphertext on the server, so
 * link lists and message search cannot be done there: this module pages backwards through the normal message
 * history API, decrypts each message with the channel key and keeps just what the Links tab and the search filters
 * need (sender, time, text, links, kind). Nothing here is ever sent to the server. The result is cached through the
 * encrypted file cache (see `history-index-store.ts`) so reopening is instant and only newer messages are scanned.
 */

/** What a message "has", for the search filter. */
export type HasKind = 'link' | 'file' | 'media' | 'voice';

export interface IndexedMessage {
	id: string;
	sender_id: string;
	sent_at: string;
	type: MessageType;
	/** Message text, or file name plus caption; capped at {@link MAX_TEXT_CHARS}. */
	text: string;
	links: string[];
	kinds: HasKind[];
}

export interface HistoryIndexState {
	v: 1;
	/** Newest first. */
	entries: IndexedMessage[];
	/** Id of the newest message seen at the last scan, whatever its type: where the next scan stops. */
	newestId?: string;
	/** Cursor of the next older page not scanned yet; absent once the start of the chat was reached. */
	backCursor?: string;
	/** The start of the chat was reached. */
	complete: boolean;
}

export const MAX_TEXT_CHARS = 2000;
/** Messages per request: the server maximum. */
export const SCAN_PAGE_SIZE = 100;
/** Pages per scan run: 10,000 messages. A further run continues from `backCursor`. */
export const SCAN_MAX_PAGES = 100;

export const emptyState = (): HistoryIndexState => ({ v: 1, entries: [], complete: false });

const UNREADABLE = new Set(['[encrypted]', '[decryption failed]']);

interface FileBody {
	name?: string;
	caption?: string;
	text?: string;
	mime?: string;
	as_document?: boolean;
}

/**
 * Turns one decrypted message into an index entry.
 *
 * @param msg - The message as received (ciphertext fields are not read).
 * @param plain - Its decrypted body: the text, or the JSON description of a file.
 * @returns The entry, or null for message types with nothing to find (invites, stickers, bot cards).
 */
export function indexMessage(msg: Pick<Message, 'id' | 'sender_id' | 'sent_at' | 'type'>, plain: string): IndexedMessage | null {
	let text = '';
	const kinds: HasKind[] = [];
	if (msg.type === 'text') {
		text = plain;
	} else if (msg.type === 'voice') {
		kinds.push('voice');
	} else if (msg.type === 'video') {
		kinds.push('media');
	} else if (msg.type === 'file') {
		let body: FileBody = {};
		try {
			body = JSON.parse(plain) as FileBody;
		} catch {
			// An unreadable description still counts as a file.
		}
		const mime = body.mime ?? '';
		const caption = body.caption ?? body.text ?? '';
		text = [body.name, caption].filter(Boolean).join(' ');
		if (!body.as_document && (mime.startsWith('image/') || mime.startsWith('video/'))) kinds.push('media');
		else if (mime.startsWith('audio/')) kinds.push('voice');
		else kinds.push('file');
		// Links count in the caption only, not in the file name.
		const links = extractLinks(caption).map((l) => l.url);
		if (links.length) kinds.push('link');
		return { id: msg.id, sender_id: msg.sender_id, sent_at: msg.sent_at, type: msg.type, text: text.slice(0, MAX_TEXT_CHARS), links, kinds };
	} else {
		return null;
	}
	const links = extractLinks(text).map((l) => l.url);
	if (links.length) kinds.push('link');
	return { id: msg.id, sender_id: msg.sender_id, sent_at: msg.sent_at, type: msg.type, text: text.slice(0, MAX_TEXT_CHARS), links, kinds };
}

/** Everything a scan needs from the outside, so it can be tested without a network, keys or IndexedDB. */
export interface ScanDeps {
	fetchPage: (cursor?: string) => Promise<Page<Message>>;
	decrypt: (msg: Message) => Promise<string>;
	load: () => Promise<HistoryIndexState | null>;
	save: (state: HistoryIndexState) => Promise<void>;
	/** Called after the cached state was loaded and after every page, so the UI can fill in as the scan goes on. */
	onProgress?: (state: HistoryIndexState) => void;
	/** Set to true to stop after the current page. */
	cancelled?: () => boolean;
	maxPages?: number;
}

const byNewest = (a: IndexedMessage, b: IndexedMessage) =>
	a.sent_at < b.sent_at ? 1 : a.sent_at > b.sent_at ? -1 : a.id < b.id ? 1 : -1;

/**
 * Brings the index up to date. First the newest pages are read until they reach a message the cache already knows
 * (so reopening only costs the new messages), then, if the start of the chat was not reached before, the older
 * pages from where the last scan stopped, up to the page cap. A message that cannot be decrypted (its channel key
 * has not arrived) is skipped and nothing is saved, so the next scan retries it.
 *
 * @returns The up-to-date state; `complete` is false when the cap was hit or the scan was cancelled.
 */
export async function scanHistory(deps: ScanDeps): Promise<HistoryIndexState> {
	const maxPages = deps.maxPages ?? SCAN_MAX_PAGES;
	const cached = await deps.load().catch(() => null);
	const state: HistoryIndexState = cached && cached.v === 1 ? { ...cached, entries: [...cached.entries] } : emptyState();
	const byId = new Map(state.entries.map((e) => [e.id, e]));
	if (cached) deps.onProgress?.(state);

	let unreadable = false;
	let pages = 0;

	const ingest = async (page: Message[]) => {
		for (const msg of page) {
			if (byId.has(msg.id)) continue;
			const plain = msg.type === 'text' || msg.type === 'file' ? await deps.decrypt(msg) : '';
			if (UNREADABLE.has(plain)) {
				unreadable = true;
				continue;
			}
			const entry = indexMessage(msg, plain);
			if (entry) {
				byId.set(entry.id, entry);
				state.entries.push(entry);
			}
		}
		state.entries.sort(byNewest);
		deps.onProgress?.({ ...state, entries: [...state.entries] });
	};

	// Phase 1: from the newest message back to what the cache already has.
	const hadCache = Boolean(cached && (cached.newestId || cached.entries.length));
	let cursor: string | undefined;
	let reachedKnown = false;
	let reachedStart = false;
	let firstPage = true;
	while (pages < maxPages && !deps.cancelled?.()) {
		const page = await deps.fetchPage(cursor);
		pages++;
		const items = page?.items ?? [];
		if (firstPage) {
			firstPage = false;
			if (items.length) state.newestId = items[0].id;
		}
		const knownHit = hadCache && items.some((m) => m.id === cached?.newestId || byId.has(m.id));
		await ingest(items);
		cursor = page?.next_cursor || undefined;
		if (!cursor) {
			reachedStart = true;
			break;
		}
		if (knownHit) {
			reachedKnown = true;
			break;
		}
		state.backCursor = cursor; // only matters when there was no cache: this is how far back we are
	}

	if (reachedStart) {
		state.complete = true;
		state.backCursor = undefined;
	} else if (reachedKnown) {
		// Keep the earlier backward position (or completeness) untouched.
		state.backCursor = cached?.backCursor;
		state.complete = cached?.complete ?? false;
		// Phase 2: continue backwards where an earlier, capped scan stopped.
		let back = state.complete ? undefined : state.backCursor;
		while (back && pages < maxPages && !deps.cancelled?.()) {
			const page = await deps.fetchPage(back);
			pages++;
			await ingest(page?.items ?? []);
			back = page?.next_cursor || undefined;
			state.backCursor = back;
			if (!back) state.complete = true;
		}
	} else if (!hadCache) {
		state.complete = false;
	}

	if (!unreadable && !deps.cancelled?.()) await deps.save(state).catch(() => undefined);
	return state;
}

/** The state without one message (it was deleted). */
export function withoutMessage(state: HistoryIndexState, id: string): HistoryIndexState {
	return { ...state, entries: state.entries.filter((e) => e.id !== id) };
}

/** The state with one entry added or replaced (a live message or an edit), keeping newest-first order. */
export function withEntry(state: HistoryIndexState, entry: IndexedMessage): HistoryIndexState {
	const entries = [...state.entries.filter((e) => e.id !== entry.id), entry].sort(byNewest);
	return { ...state, entries };
}
