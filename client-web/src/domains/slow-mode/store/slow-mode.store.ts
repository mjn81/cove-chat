import { create } from 'zustand';

/**
 * When each chat's slow mode lets the user send again, as a `performance.now()` value (monotonic, so a clock change
 * does not matter). Never persisted: a reload asks the server (`slow_mode_retry_ms` of the channel).
 */
interface SlowModeStore {
	deadlines: Record<string, number>;
	set: (channelId: string, deadline: number) => void;
	clear: (channelId: string) => void;
	reset: () => void;
}

export const useSlowModeStore = create<SlowModeStore>((set) => ({
	deadlines: {},
	set: (channelId, deadline) => set((s) => ({ deadlines: { ...s.deadlines, [channelId]: deadline } })),
	clear: (channelId) =>
		set((s) => {
			if (!(channelId in s.deadlines)) return s;
			const rest = { ...s.deadlines };
			delete rest[channelId];
			return { deadlines: rest };
		}),
	reset: () => set({ deadlines: {} }),
}));
