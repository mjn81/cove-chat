import { useEffect, useRef, useState } from 'react';

/**
 * Page activity: whether the app is on screen and in front. Background timers, animations and polling use this to
 * stop while the window is hidden (minimised, closed to the tray, another tab), so an idle client costs no CPU and
 * keeps no audio or render pipeline busy.
 *
 * - "visible" follows `document.visibilityState`.
 * - "idle" is the stricter state used for decoration only: hidden, or the window has lost focus. It is mirrored
 *   onto `<html data-app-idle>` so the stylesheet can pause CSS animations (see index.css).
 */

type Listener = (visible: boolean) => void;

const listeners = new Set<Listener>();
let installed = false;
let focused = true;

/** True when the page is not on screen. */
export function isPageHidden(): boolean {
	return typeof document !== 'undefined' && document.visibilityState === 'hidden';
}

/** True when decoration (animations, animated emoji) should be paused: hidden or unfocused. */
export function isAppIdle(): boolean {
	return isPageHidden() || !focused;
}

function applyIdleAttribute() {
	if (typeof document === 'undefined') return;
	if (isAppIdle()) document.documentElement.setAttribute('data-app-idle', '');
	else document.documentElement.removeAttribute('data-app-idle');
}

function onChange() {
	applyIdleAttribute();
	const visible = !isPageHidden();
	listeners.forEach((fn) => fn(visible));
}

/** Registers the window listeners once. Called lazily by the first subscriber and by `installPageActivity`. */
export function installPageActivity() {
	if (installed || typeof window === 'undefined') return;
	installed = true;
	focused = typeof document.hasFocus === 'function' ? document.hasFocus() : true;
	document.addEventListener('visibilitychange', onChange);
	window.addEventListener('blur', () => {
		focused = false;
		applyIdleAttribute();
		listeners.forEach((fn) => fn(!isPageHidden()));
	});
	window.addEventListener('focus', () => {
		focused = true;
		applyIdleAttribute();
	});
	applyIdleAttribute();
}

/** Calls `fn(visible)` whenever the page is shown or hidden. Returns an unsubscribe function. */
export function subscribePageVisibility(fn: Listener): () => void {
	installPageActivity();
	listeners.add(fn);
	return () => {
		listeners.delete(fn);
	};
}

/** Number of live visibility subscribers, for diagnostics and tests. */
export function pageActivityListenerCount(): number {
	return listeners.size;
}

/**
 * `setInterval` that only runs while the page is visible. The tick runs once immediately when the page comes
 * back (so state that advanced while hidden catches up), then at the normal cadence.
 *
 * @returns A function that stops the interval for good.
 */
export function setVisibleInterval(fn: () => void, ms: number): () => void {
	let id: ReturnType<typeof setInterval> | null = null;
	const start = () => {
		if (id === null) id = setInterval(fn, ms);
	};
	const stop = () => {
		if (id !== null) {
			clearInterval(id);
			id = null;
		}
	};
	if (!isPageHidden()) start();
	const unsub = subscribePageVisibility((visible) => {
		if (visible) {
			fn();
			start();
		} else {
			stop();
		}
	});
	return () => {
		stop();
		unsub();
	};
}

/** React: `true` while the page is visible. */
export function usePageVisible(): boolean {
	const [visible, setVisible] = useState(() => !isPageHidden());
	useEffect(() => subscribePageVisibility(setVisible), []);
	return visible;
}

/** React: `true` while the app is hidden or unfocused (decoration should pause). */
export function useAppIdle(): boolean {
	const [idle, setIdle] = useState(() => isAppIdle());
	useEffect(() => {
		const update = () => setIdle(isAppIdle());
		update();
		const unsub = subscribePageVisibility(update);
		window.addEventListener('focus', update);
		window.addEventListener('blur', update);
		return () => {
			unsub();
			window.removeEventListener('focus', update);
			window.removeEventListener('blur', update);
		};
	}, []);
	return idle;
}

/** React: runs `fn` every `ms` while the page is visible (and once on return). Pass `null` to disable. */
export function useVisibleInterval(fn: () => void, ms: number | null) {
	const ref = useRef(fn);
	useEffect(() => {
		ref.current = fn;
	});
	useEffect(() => {
		if (ms === null) return;
		return setVisibleInterval(() => ref.current(), ms);
	}, [ms]);
}
