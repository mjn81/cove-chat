import { create } from 'zustand';
import { noteRead, type SeenReads } from '@/domains/messages/utils/seen';

interface SeenStore {
	/** Per chat: when each other member last read it. Only filled for chats that have "Seen" receipts. */
	reads: Record<string, SeenReads>;
	/** A read_update arrived, or the member list was loaded. Moves forward only. */
	note: (channelId: string, userId: string, iso: string) => void;
	/** The member list was loaded: replaces what is known about the chat. */
	load: (channelId: string, reads: SeenReads) => void;
	/** Forget everything (the setting was turned off, or the user signed out). */
	reset: () => void;
}

export const useSeenStore = create<SeenStore>((set) => ({
	reads: {},
	note: (channelId, userId, iso) =>
		set((s) => {
			const next = noteRead(s.reads[channelId], userId, iso);
			return next === s.reads[channelId] ? s : { reads: { ...s.reads, [channelId]: next } };
		}),
	load: (channelId, reads) =>
		set((s) => {
			// Keep anything newer that a live event delivered while the list was loading.
			let merged: SeenReads = reads;
			for (const [userId, iso] of Object.entries(s.reads[channelId] ?? {})) merged = noteRead(merged, userId, iso);
			return { reads: { ...s.reads, [channelId]: merged } };
		}),
	reset: () => set({ reads: {} }),
}));
