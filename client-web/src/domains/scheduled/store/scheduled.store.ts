import { create } from 'zustand';

import { apiListScheduled } from '@/api/client';
import { applyScheduledEvent, sortScheduled, type ScheduledItem, type ScheduledUpdate } from '../utils/scheduled';

/**
 * The user's pending scheduled messages in every chat, soonest first. Loaded when the socket connects (and again
 * after a reconnect, which also catches up with what changed meanwhile) and kept current by the `scheduled_update`
 * event, which reaches all of the author's devices.
 */
interface ScheduledStore {
	items: ScheduledItem[];
	loaded: boolean;
	/** Replaces the list with the server's. A failed load keeps what is there. */
	load: () => Promise<void>;
	/** Applies one `scheduled_update` event. */
	apply: (ev: ScheduledUpdate) => void;
	/** Puts an item (the answer of a create or edit request) into the list. */
	put: (item: ScheduledItem) => void;
	/** Takes an item out. */
	remove: (id: string) => void;
	reset: () => void;
}

export const useScheduledStore = create<ScheduledStore>((set, get) => ({
	items: [],
	loaded: false,
	load: async () => {
		try {
			const items = await apiListScheduled();
			set({ items: sortScheduled(items), loaded: true });
		} catch {
			/* offline or an older server without the feature: the next connect retries */
		}
	},
	apply: (ev) => set({ items: applyScheduledEvent(get().items, ev) }),
	put: (item) => set({ items: applyScheduledEvent(get().items, { action: 'updated', id: item.id, item }) }),
	remove: (id) => set({ items: applyScheduledEvent(get().items, { action: 'deleted', id }) }),
	reset: () => set({ items: [], loaded: false }),
}));
