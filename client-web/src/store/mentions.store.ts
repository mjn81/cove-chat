import { create } from 'zustand';

import { apiGetMentionIds } from '@/api/client';
import { sortMentionIds } from '@/domains/messages/utils/mention-meta';

/**
 * Unread mentions per chat, as message ids oldest first, for the "jump to next mention" button. They are loaded when a
 * chat with unread mentions is opened (before the read receipt resets the server's counter) and extended by mentions
 * that arrive while it is open. A jump takes the id out, so the button counts down to nothing.
 */
interface MentionStore {
	ids: Record<string, string[]>;
	/** Adds ids to a chat's list. */
	add: (channelId: string, ids: string[]) => void;
	/** Takes one id out (the mention was jumped to). */
	remove: (channelId: string, id: string) => void;
	/** Forgets a chat's list. */
	clear: (channelId: string) => void;
	reset: () => void;
}

export const useMentionStore = create<MentionStore>((set) => ({
	ids: {},
	add: (channelId, ids) =>
		set((s) => {
			const merged = sortMentionIds([...(s.ids[channelId] ?? []), ...ids]);
			return { ids: { ...s.ids, [channelId]: merged } };
		}),
	remove: (channelId, id) =>
		set((s) => {
			const left = (s.ids[channelId] ?? []).filter((x) => x !== id);
			const next = { ...s.ids };
			if (left.length > 0) next[channelId] = left;
			else delete next[channelId];
			return { ids: next };
		}),
	clear: (channelId) =>
		set((s) => {
			if (!(channelId in s.ids)) return s;
			const next = { ...s.ids };
			delete next[channelId];
			return { ids: next };
		}),
	reset: () => set({ ids: {} }),
}));

/** Loads the ids of a chat's `unread` newest mentions of me into the store. A failure just leaves the list empty. */
export async function seedMentions(channelId: string, unread: number): Promise<void> {
	if (unread <= 0) return;
	try {
		const ids = await apiGetMentionIds(channelId, Math.min(unread, 50));
		useMentionStore.getState().add(channelId, ids);
	} catch {
		// The badge and counter still work; only the jump list is missing.
	}
}
