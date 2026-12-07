import { useSyncExternalStore } from 'react';
import type { ThemeAsset, ThemeDefinition } from '../types/themes.types';

/** The theme being previewed app-wide and the images it ships, so the chat background can follow the colours. */
export interface PreviewBackground {
	theme: ThemeDefinition;
	/** Keyed by archive path (`assets/...`). Empty when the previewed theme is not installed and carries no picture. */
	assets: Record<string, ThemeAsset>;
}

let current: PreviewBackground | null = null;
const listeners = new Set<() => void>();

/** Sets (or with `null` clears) the previewed background. Nothing here is persisted. */
export function setPreviewBackground(next: PreviewBackground | null): void {
	if (current === next) return;
	current = next;
	listeners.forEach((l) => l());
}

/** The previewed background right now, or `null` when no preview runs. */
export function getPreviewBackground(): PreviewBackground | null {
	return current;
}

function subscribe(listener: () => void): () => void {
	listeners.add(listener);
	return () => listeners.delete(listener);
}

/** React hook over {@link getPreviewBackground}. */
export function usePreviewBackground(): PreviewBackground | null {
	return useSyncExternalStore(subscribe, getPreviewBackground, getPreviewBackground);
}
