import { create } from 'zustand';
import { TYPING_EXPIRY_MS, clearTyping, noteTyping, pruneTyping, type TypingState } from '@/lib/typing';

interface TypingStore {
	typing: TypingState;
	/** A typing event for `userId` in `channelId` arrived. The entry expires on its own. */
	note: (channelId: string, userId: string) => void;
	/** A stop event or the person's message arrived. */
	clear: (channelId: string, userId: string) => void;
	reset: () => void;
}

let expiry: ReturnType<typeof setTimeout> | null = null;

export const useTypingStore = create<TypingStore>((set, get) => {
	// One pending timer is enough: it re-arms itself while entries remain, and costs nothing when none do.
	const arm = () => {
		if (expiry) clearTimeout(expiry);
		expiry = null;
		if (Object.keys(get().typing).length === 0) return;
		expiry = setTimeout(() => {
			expiry = null;
			set((s) => {
				const next = pruneTyping(s.typing, Date.now());
				return next === s.typing ? s : { typing: next };
			});
			arm();
		}, TYPING_EXPIRY_MS / 2);
	};
	return {
		typing: {},
		note: (channelId, userId) => {
			set((s) => ({ typing: noteTyping(s.typing, channelId, userId, Date.now()) }));
			arm();
		},
		clear: (channelId, userId) => {
			set((s) => {
				const next = clearTyping(s.typing, channelId, userId);
				return next === s.typing ? s : { typing: next };
			});
		},
		reset: () => {
			set({ typing: {} });
			arm();
		},
	};
});
