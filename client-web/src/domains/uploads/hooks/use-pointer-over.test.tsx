import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render } from '@testing-library/react';
import { useRef } from 'react';

import { usePointerOver, type DragPoint } from './use-pointer-over';

let renders = 0;
const moves: Array<DragPoint | null> = [];

function Probe() {
	const ref = useRef<HTMLDivElement>(null);
	const { over } = usePointerOver(ref, true, 0, (p) => moves.push(p));
	renders++;
	return <div ref={ref} data-testid="box" data-over={over} />;
}

const drag = (x: number, y: number) => window.dispatchEvent(Object.assign(new Event('dragover'), { clientX: x, clientY: y }));

describe('usePointerOver', () => {
	beforeEach(() => {
		vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame'] });
		renders = 0;
		moves.length = 0;
		vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
			left: 0, top: 0, right: 100, bottom: 100, width: 100, height: 100, x: 0, y: 0, toJSON: () => ({}),
		});
	});
	afterEach(() => {
		vi.useRealTimers();
		vi.restoreAllMocks();
	});

	it('re-renders only when the pointer enters or leaves, not on every move, and reports moves once per frame', () => {
		const { getByTestId } = render(<Probe />);
		const base = renders;
		act(() => {
			drag(10, 10);
			drag(20, 20);
			drag(30, 30);
			vi.advanceTimersByTime(20);
		});
		// Three events inside one frame: one measurement, one enter render.
		expect(moves).toHaveLength(1);
		expect(moves[0]).toMatchObject({ x: 30, y: 30, over: true });
		expect(getByTestId('box').dataset.over).toBe('true');
		const afterEnter = renders;
		expect(afterEnter - base).toBeLessThanOrEqual(2);
		for (let i = 0; i < 20; i++) {
			act(() => {
				drag(30 + i, 40);
				vi.advanceTimersByTime(20);
			});
		}
		expect(moves.length).toBe(21);
		// 20 moves: at most one bail-out render, never one per move.
		expect(renders - afterEnter).toBeLessThanOrEqual(1);
		act(() => {
			drag(500, 500);
			vi.advanceTimersByTime(20);
		});
		expect(getByTestId('box').dataset.over).toBe('false');
	});
});
