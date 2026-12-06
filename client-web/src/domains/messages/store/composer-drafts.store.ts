import { create } from 'zustand';

import type { QueuedAttachment } from '../hooks/use-attachments';

/** What the user has typed or attached in one chat but not sent yet. */
interface Draft {
	text: string;
	files: QueuedAttachment[];
	/** When the text was last changed (ms since the epoch): by typing here, or the time of the draft taken from another device. */
	updatedAt: number;
}

interface ComposerDraftsState {
	/** Drafts by channel id. Held in memory only: File objects cannot be persisted, and drafts need not outlive the tab. */
	drafts: Record<string, Draft>;
	/** The user typed (or inserted something): stamps the change time, which decides against a draft from another device. */
	setText: (channelId: string, text: string) => void;
	/** Takes the text of a draft synced from another device, with its time, leaving the attachments alone. */
	applyRemote: (channelId: string, text: string, updatedAt: number) => void;
	setFiles: (channelId: string, update: (prev: QueuedAttachment[]) => QueuedAttachment[]) => void;
	clear: (channelId: string) => void;
}

/** Returns `drafts` with the chat's entry replaced, or removed when it has nothing left in it. */
function withDraft(drafts: Record<string, Draft>, channelId: string, draft: Draft): Record<string, Draft> {
	const next = { ...drafts };
	if (draft.text === '' && draft.files.length === 0) delete next[channelId];
	else next[channelId] = draft;
	return next;
}

/**
 * The composer's unsent text and attachments, per chat. They live outside the composer component because the web
 * client renders a different layout tree on phone and desktop widths: crossing the breakpoint (rotating a tablet,
 * resizing the window) remounts the composer, which used to throw away what the user had typed and attached.
 */
export const useComposerDrafts = create<ComposerDraftsState>((set) => ({
	drafts: {},
	setText: (channelId, text) =>
		set((s) => ({ drafts: withDraft(s.drafts, channelId, { text, files: s.drafts[channelId]?.files ?? [], updatedAt: Date.now() }) })),
	applyRemote: (channelId, text, updatedAt) =>
		set((s) => ({ drafts: withDraft(s.drafts, channelId, { text, files: s.drafts[channelId]?.files ?? [], updatedAt }) })),
	setFiles: (channelId, update) =>
		set((s) => ({
			drafts: withDraft(s.drafts, channelId, {
				text: s.drafts[channelId]?.text ?? '',
				files: update(s.drafts[channelId]?.files ?? []),
				updatedAt: s.drafts[channelId]?.updatedAt ?? Date.now(),
			}),
		})),
	clear: (channelId) => set((s) => ({ drafts: withDraft(s.drafts, channelId, { text: '', files: [], updatedAt: Date.now() }) })),
}));
