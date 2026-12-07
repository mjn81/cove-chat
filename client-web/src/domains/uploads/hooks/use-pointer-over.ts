import { useEffect, useRef, useState, type MutableRefObject, type RefObject } from 'react';

/** Where the dragged files are relative to an element. */
export interface DragPoint {
	/** True when the pointer is over the element (or within `margin` pixels of it). */
	over: boolean;
	/** Pointer position relative to the element's top-left corner. */
	x: number;
	y: number;
}

export interface PointerOver {
	/** Whether the pointer is over the element. Changes React state only when it flips, never per pointer move. */
	over: boolean;
	/** The latest pointer position. Read it from a frame loop or an `onMove` callback, not during render. */
	point: MutableRefObject<DragPoint | null>;
}

/**
 * Follows a file drag across the window and reports where the pointer is relative to one element. The browser only
 * sends `dragover` to the element under the pointer, so the overlay and the cards listen on the window instead.
 *
 * Moves are measured at most once per frame and written to a ref, so dragging re-renders nothing: React only hears
 * when the pointer enters or leaves. Things that follow the pointer (the dot halo, the drag chip) read the ref or
 * subscribe through `onMove`.
 *
 * @param ref - The element to measure against.
 * @param active - Listen only while a drag is in progress.
 * @param margin - Pixels around the element that still count as over it.
 * @param onMove - Called once per frame with the latest position, or null when the drag ends.
 */
export function usePointerOver(
	ref: RefObject<HTMLElement | null>,
	active: boolean,
	margin = 0,
	onMove?: (point: DragPoint | null) => void,
): PointerOver {
	const [over, setOver] = useState(false);
	const point = useRef<DragPoint | null>(null);
	const move = useRef(onMove);
	useEffect(() => {
		move.current = onMove;
	});

	useEffect(() => {
		if (!active) return;
		let frame = 0;
		let latest: MouseEvent | null = null;
		const flush = () => {
			frame = 0;
			const el = ref.current;
			const e = latest;
			if (!el || !e) return;
			const r = el.getBoundingClientRect();
			const next: DragPoint = {
				x: e.clientX - r.left,
				y: e.clientY - r.top,
				over:
					e.clientX >= r.left - margin &&
					e.clientX <= r.right + margin &&
					e.clientY >= r.top - margin &&
					e.clientY <= r.bottom + margin,
			};
			point.current = next;
			setOver(next.over);
			move.current?.(next);
		};
		// dragover fires far more often than the screen refreshes: keep the newest event, measure once per frame.
		const measure = (e: DragEvent) => {
			latest = e;
			if (!frame) frame = requestAnimationFrame(flush);
		};
		const clear = () => {
			cancelAnimationFrame(frame);
			frame = 0;
			latest = null;
			point.current = null;
			setOver(false);
			move.current?.(null);
		};
		const onLeave = (e: DragEvent) => {
			if (e.relatedTarget === null) clear();
		};
		window.addEventListener('dragover', measure);
		window.addEventListener('dragenter', measure);
		window.addEventListener('dragleave', onLeave);
		window.addEventListener('drop', clear);
		return () => {
			cancelAnimationFrame(frame);
			window.removeEventListener('dragover', measure);
			window.removeEventListener('dragenter', measure);
			window.removeEventListener('dragleave', onLeave);
			window.removeEventListener('drop', clear);
			point.current = null;
		};
	}, [ref, active, margin]);

	return { over: active && over, point };
}
