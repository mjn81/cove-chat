import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { setCoveIconStyle } from '@cove-suite/icons';
import { apiGetVersion } from '@/api/client';
import { DEFAULT_LAYOUT_DIRECTION, isLayoutDirectionChoice, type LayoutDirectionChoice } from '@/i18n/direction';
import type { ThemeDefinition, ThemeMode } from '@/domains/themes/types/themes.types';
import type { ChatBackgroundChoice } from '@/domains/themes/utils/chat-backgrounds';
import { DEFAULT_THEME_ID, isBuiltinThemeId } from '@/domains/themes/data/builtin-themes';
import { resolveTheme } from '@/domains/themes/utils/resolve-theme';
import {
	backgroundAfterThemeChange,
	definitionFor,
	normalizeThemeSettings,
} from '@/domains/themes/utils/theme-settings';

export type SidebarTab = 'all' | 'dms' | 'channels';
export type MessageLayout = 'bubbles' | 'rows';
/** Icon set: Lucide-style strokes (default) or the hand-drawn Cove doodles. */
export type IconStyle = 'standard' | 'doodle';
export const isIconStyle = (v: unknown): v is IconStyle => v === 'standard' || v === 'doodle';

export interface AppSlice {
	appVersion: string;
	wsState: 'connecting' | 'connected' | 'disconnected';
	/**
	 * The appearance actually on screen. Derived from `mode` and the selected theme (a dark-only theme stays dark in
	 * light mode), never set directly; read it wherever "is it dark?" matters.
	 */
	theme: ThemeMode;
	/** The user's light/dark preference. */
	mode: ThemeMode;
	/** Selected theme id: a built-in, or the id of `customTheme`. */
	themeId: string;
	/** Snapshot of the selected installed theme (null for built-ins); see `ThemeSettings.customTheme`. */
	customTheme: ThemeDefinition | null;
	chatBackground: ChatBackgroundChoice;
	/** How messages are drawn: chat bubbles (own on the trailing side) or flat full-width rows. */
	messageLayout: MessageLayout;
	/** Which icon set every icon draws. Default 'standard' for everyone. */
	iconStyle: IconStyle;
	/** UI layout direction: follow the language, or force one. Layout only; message text is always per content. */
	layoutDirection: LayoutDirectionChoice;

	isLeftSidebarOpen: boolean;
	isRightSidebarOpen: boolean;
	sidebarTab: SidebarTab;

	// Notification Settings
	enableDesktopNotifications: boolean;
	enableNotificationSounds: boolean;
	/** Whether @everyone / @here notify in a muted chat (a mention by name always does). Off by default. */
	notifyEveryoneInMuted: boolean;

	// Voice Settings
	preferredMicId: string;
	setPreferredMicId: (id: string) => void;

	fetchVersion: () => Promise<void>;
	setWsState: (s: AppSlice['wsState']) => void;
	/** Sets the light/dark preference. */
	setMode: (mode: ThemeMode) => void;
	/** Selects a theme (built-in, or an installed one whose validated definition is passed in). */
	selectTheme: (theme: ThemeDefinition) => void;
	/** Back to the Cove theme and no chat background; the light/dark preference is kept. */
	resetTheme: () => void;
	setChatBackground: (bg: ChatBackgroundChoice) => void;
	setMessageLayout: (layout: MessageLayout) => void;
	setIconStyle: (style: IconStyle) => void;
	setLayoutDirection: (choice: LayoutDirectionChoice) => void;
	setLeftSidebarOpen: (open: boolean) => void;
	setRightSidebarOpen: (open: boolean) => void;
	setSidebarTab: (tab: SidebarTab) => void;
	setEnableDesktopNotifications: (enabled: boolean) => void;
	setEnableNotificationSounds: (enabled: boolean) => void;
	setNotifyEveryoneInMuted: (enabled: boolean) => void;
}

/** The on-screen mode for a selection; the single derivation behind `AppSlice.theme`. */
function effectiveMode(mode: ThemeMode, themeId: string, customTheme: ThemeDefinition | null): ThemeMode {
	return resolveTheme(definitionFor(themeId, customTheme), mode).mode;
}

/** Brings stored settings of an older version up to date. */
export function migrateSettings(persisted: unknown, fromVersion: number): object {
	const old = { ...((persisted as object | null) ?? {}) } as { chatBackground?: unknown; layoutDirection?: unknown };
	if (fromVersion < 2 && old.chatBackground === 'none') old.chatBackground = 'theme';
	if (fromVersion < 3 && !isLayoutDirectionChoice(old.layoutDirection)) old.layoutDirection = DEFAULT_LAYOUT_DIRECTION;
	return { ...old, ...normalizeThemeSettings(old) };
}

export const useAppStore = create<AppSlice>()(
	persist(
		(set, get) => ({
			appVersion: 'V...',
			wsState: 'disconnected',
			theme: 'dark',
			mode: 'dark',
			themeId: 'cove',
			customTheme: null,
			chatBackground: 'theme',
			messageLayout: 'bubbles',
				iconStyle: 'standard',
			isLeftSidebarOpen: false,
			isRightSidebarOpen: false,
			sidebarTab: 'all',
			layoutDirection: DEFAULT_LAYOUT_DIRECTION,
			enableDesktopNotifications: true,
			enableNotificationSounds: true,
			notifyEveryoneInMuted: false,
			preferredMicId: 'default',

			setWsState: (wsState) => set({ wsState }),
			setMode: (mode) => {
				const { themeId, customTheme } = get();
				set({ mode, theme: effectiveMode(mode, themeId, customTheme) });
			},
			selectTheme: (def) => {
				const { mode, chatBackground } = get();
				const customTheme = isBuiltinThemeId(def.id) ? null : def;
				set({
					themeId: def.id,
					customTheme,
					theme: effectiveMode(mode, def.id, customTheme),
					chatBackground: backgroundAfterThemeChange(chatBackground, def),
				});
			},
			resetTheme: () => {
				const { mode } = get();
				set({ themeId: DEFAULT_THEME_ID, customTheme: null, theme: effectiveMode(mode, DEFAULT_THEME_ID, null), chatBackground: 'theme' });
			},
			setChatBackground: (chatBackground) => set({ chatBackground }),
			setMessageLayout: (messageLayout) => set({ messageLayout }),
				setIconStyle: (iconStyle) => set({ iconStyle }),
			setLeftSidebarOpen: (isLeftSidebarOpen) => set({ isLeftSidebarOpen }),
			setRightSidebarOpen: (isRightSidebarOpen) => set({ isRightSidebarOpen }),
			setSidebarTab: (sidebarTab) => set({ sidebarTab }),
			setEnableDesktopNotifications: (enableDesktopNotifications) =>
				set({ enableDesktopNotifications }),
			setEnableNotificationSounds: (enableNotificationSounds) =>
				set({ enableNotificationSounds }),
			setNotifyEveryoneInMuted: (notifyEveryoneInMuted) => set({ notifyEveryoneInMuted }),
			setLayoutDirection: (layoutDirection) => set({ layoutDirection }),
			setPreferredMicId: (preferredMicId) => set({ preferredMicId }),

			fetchVersion: async () => {
				try {
					const res = await apiGetVersion();
					set({ appVersion: res.version });
				} catch {
					console.error('Failed to fetch version');
				}
			},
		}),
		{
			name: 'app-settings',
			// v1: `theme: 'dark' | 'light'` became `mode` plus a selected `themeId` (see `normalizeThemeSettings`).
			// v2: the chat wallpaper became a theme setting ('theme' is the default). A stored 'none' from an older version was
			// only the old default, not a choice, so it moves to 'theme' once; a 'none' picked later is kept.
			// v3: the layout direction no longer follows the language; a stored 'language' choice becomes 'ltr'.
			version: 3,
			migrate: (persisted, fromVersion) => migrateSettings(persisted, fromVersion),
			partialize: (s) => ({
				mode: s.mode,
				themeId: s.themeId,
				customTheme: s.customTheme,
				chatBackground: s.chatBackground,
				messageLayout: s.messageLayout,
					iconStyle: s.iconStyle,
				layoutDirection: s.layoutDirection,
				enableDesktopNotifications: s.enableDesktopNotifications,
				enableNotificationSounds: s.enableNotificationSounds,
				notifyEveryoneInMuted: s.notifyEveryoneInMuted,
				preferredMicId: s.preferredMicId,
			}),
			// Every load goes through the same validation, so edited or stale storage cannot inject an invalid theme.
			merge: (persisted, current) => {
				const themeSettings = normalizeThemeSettings(persisted);
				return {
					...current,
					...(persisted as object),
					...themeSettings,
					messageLayout: (persisted as { messageLayout?: unknown } | null)?.messageLayout === 'rows' ? 'rows' : 'bubbles',
						iconStyle: isIconStyle((persisted as { iconStyle?: unknown } | null)?.iconStyle) ? (persisted as { iconStyle: IconStyle }).iconStyle : 'standard',
					layoutDirection: isLayoutDirectionChoice((persisted as { layoutDirection?: unknown } | null)?.layoutDirection)
						? (persisted as { layoutDirection: LayoutDirectionChoice }).layoutDirection
						: DEFAULT_LAYOUT_DIRECTION,
					theme: effectiveMode(themeSettings.mode, themeSettings.themeId, themeSettings.customTheme),
				};
			},
		},
	),
);

// Every icon component reads the active style from the pack; keep it in step with the setting (the store is hydrated synchronously).
setCoveIconStyle(useAppStore.getState().iconStyle);
useAppStore.subscribe((s) => setCoveIconStyle(s.iconStyle));
