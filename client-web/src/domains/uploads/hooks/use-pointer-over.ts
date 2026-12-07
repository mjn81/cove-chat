import { useEffect, useState, type RefObject } from 'react';

/** Where the dragged files are relative to an element. */
export interface DragPoint {
	/** True when the pointer is over the element (or within `margin` pixels of it). */
	over: boolean;
	/** Pointer position relative to the element's top-left corner. */
	x: number;
	y: number;
}

/**
 * Follows a file drag across the window and reports where the pointer is relative to one element. The browser only
 * sends `dragover` to the element under the pointer, so the overlay and the cards listen on the window instead.
 *
 * @param ref - The element to measure against.
 * @param active - Listen only while a drag is in progress.
 * @param margin - Pixels around the element that still count as over it.
 * @returns the latest position, or null when there is no drag.
 */
export function usePointerOver(ref: RefObject<HTMLElement | null>, active: boolean, margin = 0): DragPoint | null {
	const [point, setPoint] = useState<DragPoint | null>(null);

	useEffect(() => {
		if (!active) return;
		let frame = 0;
		const measure = (e: DragEvent) => {
			const el = ref.current;
			if (!el) return;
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
			// One update per frame: dragover fires far more often than the screen refreshes.
			cancelAnimationFrame(frame);
			frame = requestAnimationFrame(() => setPoint(next));
		};
		const clear = () => {
			cancelAnimationFrame(frame);
			setPoint(null);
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
		};
	}, [ref, active, margin]);

	return active ? point : null;
}
