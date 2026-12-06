import { create } from 'zustand';

/**
 * A request from the moderation queue to show a reported message: the chat is opened and ChatArea scrolls to it.
 * `n` makes the same message jumpable twice.
 */
interface ReportJumpStore {
	request: { channelId: string; messageId: string; n: number } | null;
	jump: (channelId: string, messageId: string) => void;
	clear: () => void;
}

export const useReportJump = create<ReportJumpStore>((set, get) => ({
	request: null,
	jump: (channelId, messageId) => set({ request: { channelId, messageId, n: (get().request?.n ?? 0) + 1 } }),
	clear: () => set({ request: null }),
}));
