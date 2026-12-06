import type { KeyboardEvent } from 'react';

/**
 * Opens the keyboard context menu on a focused element: the Menu key or Shift+F10 (browsers do not always raise
 * `contextmenu` for these on a div, and when they do the position is arbitrary), anchored just inside the element.
 *
 * @returns true when the key was handled.
 */
export function openMenuFromKeyboard(e: KeyboardEvent<HTMLElement>): boolean {
	if (!(e.key === 'ContextMenu' || (e.key === 'F10' && e.shiftKey))) return false;
	if (e.target !== e.currentTarget) return false;
	e.preventDefault();
	const r = e.currentTarget.getBoundingClientRect();
	const rtl = document.documentElement.dir === 'rtl';
	e.currentTarget.dispatchEvent(
		new MouseEvent('contextmenu', {
			bubbles: true,
			cancelable: true,
			button: 2,
			clientX: rtl ? r.right - 24 : r.left + 24,
			clientY: Math.min(r.top + 16, r.bottom),
		}),
	);
	return true;
}
