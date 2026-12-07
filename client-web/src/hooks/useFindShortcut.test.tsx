import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render } from '@testing-library/react';

import { useFindShortcut } from './useFindShortcut';

function Probe({ onFind, enabled }: { onFind: () => void; enabled?: boolean }) {
	useFindShortcut(onFind, enabled);
	return <input aria-label="field" />;
}

describe('useFindShortcut', () => {
	it('runs on Ctrl+F and Cmd+F and cancels the browser find bar', () => {
		const onFind = vi.fn();
		render(<Probe onFind={onFind} />);
		const ctrl = new KeyboardEvent('keydown', { key: 'f', ctrlKey: true, bubbles: true, cancelable: true });
		window.dispatchEvent(ctrl);
		expect(onFind).toHaveBeenCalledTimes(1);
		expect(ctrl.defaultPrevented).toBe(true);
		fireEvent.keyDown(document.body, { key: 'F', metaKey: true });
		expect(onFind).toHaveBeenCalledTimes(2);
	});

	it('also fires from inside a text field', () => {
		const onFind = vi.fn();
		const { getByLabelText } = render(<Probe onFind={onFind} />);
		fireEvent.keyDown(getByLabelText('field'), { key: 'f', ctrlKey: true });
		expect(onFind).toHaveBeenCalledTimes(1);
	});

	it('ignores other keys, Ctrl+Shift+F, Ctrl+Alt+F and a disabled hook', () => {
		const onFind = vi.fn();
		const { rerender } = render(<Probe onFind={onFind} />);
		fireEvent.keyDown(document.body, { key: 'f' });
		fireEvent.keyDown(document.body, { key: 'g', ctrlKey: true });
		fireEvent.keyDown(document.body, { key: 'f', ctrlKey: true, shiftKey: true });
		fireEvent.keyDown(document.body, { key: 'f', ctrlKey: true, altKey: true });
		expect(onFind).not.toHaveBeenCalled();
		rerender(<Probe onFind={onFind} enabled={false} />);
		fireEvent.keyDown(document.body, { key: 'f', ctrlKey: true });
		expect(onFind).not.toHaveBeenCalled();
	});
});
