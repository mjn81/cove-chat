import { useEffect, useRef } from 'react';

/**
 * Runs `onFind` on Ctrl+F (Cmd+F on a Mac) and stops the browser from handling it, so the desktop app's web view
 * (WebView2) does not open its own find bar on top of the app's search. The listener is on the window in the capture
 * phase, so it also fires while the focus is in a text field.
 */
export function useFindShortcut(onFind: () => void, enabled = true): void {
	const latest = useRef(onFind);
	useEffect(() => {
		latest.current = onFind;
	});
	useEffect(() => {
		if (!enabled) return;
		const onKey = (e: KeyboardEvent) => {
			if (!(e.ctrlKey || e.metaKey) || e.altKey || e.shiftKey || e.key.toLowerCase() !== 'f') return;
			e.preventDefault();
			e.stopPropagation();
			latest.current();
		};
		window.addEventListener('keydown', onKey, true);
		return () => window.removeEventListener('keydown', onKey, true);
	}, [enabled]);
}
