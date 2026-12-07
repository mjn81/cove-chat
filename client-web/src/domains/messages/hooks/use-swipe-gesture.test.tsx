import { useRef } from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { hasTextSelection, lockAxis, startsOnInteractive } from '../utils/swipe-reply';
import { useSwipeGesture } from './use-swipe-gesture';

function Row({ onCommit, enabled = true }: { onCommit: (a: string) => void; enabled?: boolean }) {
	const bodyRef = useRef<HTMLDivElement>(null);
	const { handlers } = useSwipeGesture({ enabled, onCommit, bodyRef });
	return (
		<div data-testid="row" ref={bodyRef} {...handlers}>
			<span data-testid="text">hello</span>
			<a href="https://example.com" data-testid="link">
				link
			</a>
			<button data-testid="btn">b</button>
		</div>
	);
}

// jsdom has no PointerEvent constructor with coordinates; fireEvent.pointerX maps onto MouseEvent init.
const drag = (el: Element, from: [number, number], to: [number, number], pointerType = 'mouse') => {
	fireEvent.pointerDown(el, { clientX: from[0], clientY: from[1], pointerId: 1, pointerType, button: 0 });
	fireEvent.pointerMove(el, { clientX: to[0], clientY: to[1], pointerId: 1, pointerType });
	fireEvent.pointerUp(el, { clientX: to[0], clientY: to[1], pointerId: 1, pointerType });
};

afterEach(() => {
	window.getSelection()?.removeAllRanges();
});

describe('swipe gesture (pointer events)', () => {
	it('a mouse drag left past the threshold replies, right forwards', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} />);
		drag(screen.getByTestId('row'), [300, 50], [200, 52]);
		expect(onCommit).toHaveBeenLastCalledWith('reply');
		drag(screen.getByTestId('row'), [100, 50], [200, 52]);
		expect(onCommit).toHaveBeenLastCalledWith('forward');
	});

	it('also works for touch pointers', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} />);
		drag(screen.getByTestId('row'), [300, 50], [200, 50], 'touch');
		expect(onCommit).toHaveBeenCalledWith('reply');
	});

	it('does not commit a short drag', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} />);
		drag(screen.getByTestId('row'), [300, 50], [270, 50]);
		expect(onCommit).not.toHaveBeenCalled();
	});

	it('ignores a mostly vertical drag', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} />);
		drag(screen.getByTestId('row'), [300, 50], [200, 250]);
		expect(onCommit).not.toHaveBeenCalled();
	});

	it('ignores drags that start on links and buttons', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} />);
		drag(screen.getByTestId('link'), [300, 50], [150, 50]);
		drag(screen.getByTestId('btn'), [300, 50], [150, 50]);
		expect(onCommit).not.toHaveBeenCalled();
	});

	it('does nothing when disabled (selection mode)', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} enabled={false} />);
		drag(screen.getByTestId('row'), [300, 50], [150, 50]);
		expect(onCommit).not.toHaveBeenCalled();
	});

	it('text-selection guard: a mouse drag that selected text never swipes', () => {
		const onCommit = vi.fn();
		render(<Row onCommit={onCommit} />);
		const text = screen.getByTestId('text');
		const range = document.createRange();
		range.selectNodeContents(text);
		window.getSelection()?.removeAllRanges();
		window.getSelection()?.addRange(range);
		drag(screen.getByTestId('row'), [300, 50], [150, 50]);
		expect(onCommit).not.toHaveBeenCalled();
	});
});

describe('swipe helpers', () => {
	it('classifies the axis only after the slop', () => {
		expect(lockAxis(3, 2)).toBeNull();
		expect(lockAxis(30, 5)).toBe('h');
		expect(lockAxis(10, 30)).toBe('v');
		expect(lockAxis(20, 20)).toBe('v');
	});

	it('detects interactive start targets', () => {
		const a = document.createElement('a');
		const inner = document.createElement('span');
		a.appendChild(inner);
		expect(startsOnInteractive(inner)).toBe(true);
		expect(startsOnInteractive(document.createElement('div'))).toBe(false);
		expect(startsOnInteractive(null)).toBe(false);
	});

	it('detects a non-empty text selection', () => {
		expect(hasTextSelection(null)).toBe(false);
		expect(hasTextSelection(window.getSelection())).toBe(false);
	});
});
