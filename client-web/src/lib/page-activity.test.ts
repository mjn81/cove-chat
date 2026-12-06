import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
	installPageActivity,
	isAppIdle,
	isPageHidden,
	pageActivityListenerCount,
	setVisibleInterval,
	subscribePageVisibility,
} from './page-activity';

function setVisibility(state: 'visible' | 'hidden') {
	Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => state });
	document.dispatchEvent(new Event('visibilitychange'));
}

describe('page activity', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		installPageActivity();
		setVisibility('visible');
		window.dispatchEvent(new Event('focus'));
	});

	afterEach(() => {
		vi.useRealTimers();
	});

	it('reports hidden and idle states', () => {
		expect(isPageHidden()).toBe(false);
		expect(isAppIdle()).toBe(false);
		setVisibility('hidden');
		expect(isPageHidden()).toBe(true);
		expect(isAppIdle()).toBe(true);
		expect(document.documentElement.hasAttribute('data-app-idle')).toBe(true);
	});

	it('marks the app idle on blur and clears it on focus', () => {
		window.dispatchEvent(new Event('blur'));
		expect(isAppIdle()).toBe(true);
		expect(document.documentElement.hasAttribute('data-app-idle')).toBe(true);
		window.dispatchEvent(new Event('focus'));
		expect(isAppIdle()).toBe(false);
		expect(document.documentElement.hasAttribute('data-app-idle')).toBe(false);
	});

	it('notifies subscribers and stops after unsubscribe', () => {
		const fn = vi.fn();
		const unsub = subscribePageVisibility(fn);
		setVisibility('hidden');
		expect(fn).toHaveBeenLastCalledWith(false);
		setVisibility('visible');
		expect(fn).toHaveBeenLastCalledWith(true);
		unsub();
		fn.mockClear();
		setVisibility('hidden');
		expect(fn).not.toHaveBeenCalled();
	});

	it('setVisibleInterval ticks while visible, pauses while hidden, catches up on return', () => {
		const fn = vi.fn();
		const stop = setVisibleInterval(fn, 1000);
		vi.advanceTimersByTime(3000);
		expect(fn).toHaveBeenCalledTimes(3);

		setVisibility('hidden');
		fn.mockClear();
		vi.advanceTimersByTime(60_000);
		expect(fn).not.toHaveBeenCalled();
		expect(vi.getTimerCount()).toBe(0);

		setVisibility('visible');
		expect(fn).toHaveBeenCalledTimes(1);
		vi.advanceTimersByTime(2000);
		expect(fn).toHaveBeenCalledTimes(3);

		stop();
		expect(vi.getTimerCount()).toBe(0);
	});

	it('setVisibleInterval does not start while hidden and releases its subscription on stop', () => {
		setVisibility('hidden');
		const before = pageActivityListenerCount();
		const fn = vi.fn();
		const stop = setVisibleInterval(fn, 500);
		expect(vi.getTimerCount()).toBe(0);
		expect(pageActivityListenerCount()).toBe(before + 1);
		stop();
		expect(pageActivityListenerCount()).toBe(before);
	});
});
