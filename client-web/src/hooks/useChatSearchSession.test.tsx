import { describe, expect, it } from 'vitest';
import { act, renderHook } from '@testing-library/react';

import { NO_FILTERS } from '@/lib/history-filter';
import { useChatSearchSession } from './useChatSearchSession';

describe('useChatSearchSession', () => {
	it('opens, and signals the field to take the focus every time it is opened', () => {
		const { result } = renderHook(() => useChatSearchSession('c1'));
		expect(result.current.open).toBe(false);
		act(() => result.current.openSearch());
		expect(result.current.open).toBe(true);
		const first = result.current.focusTick;
		act(() => result.current.openSearch()); // Ctrl+F while already open
		expect(result.current.focusTick).toBe(first + 1);
	});

	it('clears the text, filters and results when it is closed, so reopening starts empty', () => {
		const { result } = renderHook(() => useChatSearchSession('c1'));
		act(() => result.current.openSearch());
		act(() => result.current.changeFilters({ ...NO_FILTERS, query: 'the', senderId: 'u1' }));
		act(() => result.current.hideList());
		expect(result.current.listShown).toBe(false);
		act(() => result.current.closeSearch());
		expect(result.current.open).toBe(false);
		expect(result.current.filters).toEqual(NO_FILTERS);
		act(() => result.current.openSearch());
		expect(result.current.filters.query).toBe('');
		expect(result.current.listShown).toBe(true);
	});

	it('typing shows the results list again after a jump hid it', () => {
		const { result } = renderHook(() => useChatSearchSession('c1'));
		act(() => result.current.hideList());
		act(() => result.current.changeFilters({ ...NO_FILTERS, query: 'a' }));
		expect(result.current.listShown).toBe(true);
	});

	it('starts closed and empty in another chat', () => {
		const { result, rerender } = renderHook(({ id }) => useChatSearchSession(id), { initialProps: { id: 'c1' } });
		act(() => result.current.openSearch());
		act(() => result.current.changeFilters({ ...NO_FILTERS, query: 'the' }));
		rerender({ id: 'c2' });
		expect(result.current.open).toBe(false);
		expect(result.current.filters).toEqual(NO_FILTERS);
	});
});
