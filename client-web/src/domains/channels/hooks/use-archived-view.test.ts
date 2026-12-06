import { act, renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { useArchivedView } from './use-archived-view';

describe('useArchivedView', () => {
	it('shows the archived view only after it was opened and while something is archived', () => {
		const { result, rerender } = renderHook(({ n }) => useArchivedView(n), { initialProps: { n: 1 } });
		expect(result.current.showArchived).toBe(false);
		act(() => result.current.setShowArchived(true));
		expect(result.current.showArchived).toBe(true);
		rerender({ n: 2 });
		expect(result.current.showArchived).toBe(true);
	});

	it('does not reopen the view when a chat is archived after the last one left it', () => {
		const { result, rerender } = renderHook(({ n }) => useArchivedView(n), { initialProps: { n: 1 } });
		act(() => result.current.setShowArchived(true));
		// The last archived chat is brought back by a new message: the view closes.
		rerender({ n: 0 });
		expect(result.current.showArchived).toBe(false);
		// Another chat is archived later: the user stays on the main list.
		rerender({ n: 1 });
		expect(result.current.showArchived).toBe(false);
	});
});
