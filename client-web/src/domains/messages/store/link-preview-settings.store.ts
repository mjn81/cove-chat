import { create } from 'zustand';
import { persist } from 'zustand/middleware';

/** Per-device link preview preference. On by default: previews are built here and sent encrypted with the message. */
interface LinkPreviewSettingsState {
	/** "Generate link previews". */
	enabled: boolean;
	setEnabled: (enabled: boolean) => void;
}

export const useLinkPreviewSettings = create<LinkPreviewSettingsState>()(
	persist(
		(set) => ({
			enabled: true,
			setEnabled: (enabled) => set({ enabled }),
		}),
		{ name: 'cove_link_preview_settings' },
	),
);
