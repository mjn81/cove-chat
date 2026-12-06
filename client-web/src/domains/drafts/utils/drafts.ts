/**
 * Synced drafts: the rules, free of React and the network so they can be tested alone.
 *
 * What the user typed in a chat but has not sent is kept locally at once (the composer drafts store) and sent to the
 * server, encrypted with the chat key, a moment after typing stops. The server relays it to the user's other devices,
 * which take it unless the user is typing there.
 */

/** How long typing must pause before the draft is sent to the server. */
export const DRAFT_SYNC_DELAY_MS = 1500;

/** The longest draft preview shown in the chat list (characters); the row truncates further by width. */
export const DRAFT_PREVIEW_MAX = 80;

/** What is known about a chat's composer when a draft arrives from another device. */
export interface RemoteDraftContext {
	/** The composer of that chat has the keyboard focus. */
	focused: boolean;
	/** A local change has not reached the server yet (timer pending or request in flight): the user is mid-edit. */
	dirty: boolean;
	/** When the local text was last changed, or 0 when there is none. */
	localUpdatedAt: number;
}

/**
 * Whether a draft that arrived from another device replaces the local text: never while the composer is focused or
 * has an unsynced change (it would overwrite what the user is typing), otherwise when it is newer.
 */
export function shouldTakeRemoteDraft(ctx: RemoteDraftContext, remoteUpdatedAt: number): boolean {
	if (ctx.focused || ctx.dirty) return false;
	return remoteUpdatedAt > ctx.localUpdatedAt;
}

/** Whether another device's deletion (it sent the message, or cleared the box) empties the local draft. */
export function shouldDropForRemoteDelete(ctx: Pick<RemoteDraftContext, 'focused' | 'dirty'>): boolean {
	return !ctx.focused && !ctx.dirty;
}

/** The text of a draft as a one-line preview: line breaks and runs of spaces collapse, long text is cut with an ellipsis. */
export function draftPreview(text: string | undefined, max = DRAFT_PREVIEW_MAX): string {
	const flat = (text ?? '').replace(/\s+/g, ' ').trim();
	if (!flat) return '';
	const chars = [...flat];
	return chars.length > max ? `${chars.slice(0, max).join('').trimEnd()}…` : flat;
}

/**
 * The draft preview a chat row shows in place of its last message ("Draft: ..."), or '' when the row shows the usual
 * subtitle. The open chat shows its draft in the composer instead, and a call or someone typing takes the line first.
 */
export function rowDraftPreview(draftText: string | undefined, state: { isActive: boolean; hasVoice: boolean; someoneTyping: boolean }): string {
	if (state.isActive || state.hasVoice || state.someoneTyping) return '';
	return draftPreview(draftText);
}

interface Timers {
	set: (fn: () => void, ms: number) => unknown;
	clear: (handle: unknown) => void;
}

const realTimers: Timers = { set: (fn, ms) => setTimeout(fn, ms), clear: (h) => clearTimeout(h as ReturnType<typeof setTimeout>) };

/**
 * Sends a chat's draft after typing pauses, never on every keystroke. `push` reads the current local text and saves
 * or deletes it on the server; the syncer calls it once per quiet period, and one chat's requests never overlap, so
 * a slow request cannot be overtaken by the next one. A request that fails is dropped: the next edit tries again.
 */
export class DraftSyncer {
	private timers = new Map<string, unknown>();
	private inflight = new Map<string, Promise<void>>();

	private readonly push: (channelId: string) => Promise<void>;
	private readonly delayMs: number;
	private readonly clock: Timers;

	constructor(push: (channelId: string) => Promise<void>, delayMs: number = DRAFT_SYNC_DELAY_MS, clock: Timers = realTimers) {
		this.push = push;
		this.delayMs = delayMs;
		this.clock = clock;
	}

	/** The text of a chat changed: (re)start its quiet period. */
	touch(channelId: string): void {
		const old = this.timers.get(channelId);
		if (old !== undefined) this.clock.clear(old);
		this.timers.set(
			channelId,
			this.clock.set(() => {
				this.timers.delete(channelId);
				void this.run(channelId);
			}, this.delayMs),
		);
	}

	/** Sends now what is waiting for the quiet period (blur, chat switch, send, page hide); resolves when the chat's requests are done. */
	flush(channelId: string): Promise<void> {
		const t = this.timers.get(channelId);
		if (t !== undefined) {
			this.clock.clear(t);
			this.timers.delete(channelId);
			return this.run(channelId);
		}
		return this.inflight.get(channelId) ?? Promise.resolve();
	}

	/** Like {@link flush}, but sends even when nothing is waiting: used after sending a message, which must end up as a deletion. */
	force(channelId: string): Promise<void> {
		const t = this.timers.get(channelId);
		if (t !== undefined) {
			this.clock.clear(t);
			this.timers.delete(channelId);
		}
		return this.run(channelId);
	}

	flushAll(): Promise<void> {
		const ids = new Set([...this.timers.keys(), ...this.inflight.keys()]);
		return Promise.all([...ids].map((id) => this.flush(id))).then(() => undefined);
	}

	/** True while the chat has a change the server has not got yet. */
	isDirty(channelId: string): boolean {
		return this.timers.has(channelId) || this.inflight.has(channelId);
	}

	/** Forgets everything waiting (logout). */
	reset(): void {
		for (const t of this.timers.values()) this.clock.clear(t);
		this.timers.clear();
		this.inflight.clear();
	}

	private run(channelId: string): Promise<void> {
		const previous = this.inflight.get(channelId) ?? Promise.resolve();
		const next: Promise<void> = previous
			.then(() => this.push(channelId))
			.catch(() => undefined)
			.finally(() => {
				if (this.inflight.get(channelId) === next) this.inflight.delete(channelId);
			});
		this.inflight.set(channelId, next);
		return next;
	}
}
