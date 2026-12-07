import { useCallback, useRef, useState } from 'react';
import type { PointerEvent as ReactPointerEvent } from 'react';

import { hasTextSelection, lockAxis, startsOnInteractive, swipeAction, swipeOffset, type SwipeAction } from '../utils/swipe-reply';

interface Options {
	/** Gestures are ignored while false (selection mode, editing, pending messages). */
	enabled: boolean;
	onCommit: (action: SwipeAction) => void;
}

/**
 * Swipe to reply (left) or forward (right) for touch, mouse and trackpad, built on pointer events.
 *
 * - A drag that starts on a link, button, media control or input is ignored.
 * - A mostly vertical drag is a scroll and is ignored (touch also relies on `touch-action: pan-y`).
 * - With a mouse, text the user selects while dragging wins: as soon as a selection exists the swipe is dropped,
 *   so click-drag text selection keeps working.
 */
export function useSwipeGesture({ enabled, onCommit }: Options) {
	const [dragX, setDragX] = useState(0);
	const start = useRef<{ x: number; y: number; id: number } | null>(null);
	const lock = useRef<'h' | 'v' | null>(null);
	const armed = useRef(false);
	const latest = useRef(0);
	const swiped = useRef(false);

	const reset = useCallback(() => {
		start.current = null;
		lock.current = null;
		armed.current = false;
		latest.current = 0;
		setDragX(0);
	}, []);

	const onPointerDown = (e: ReactPointerEvent<HTMLElement>) => {
		if (!enabled) return;
		if (e.pointerType === 'mouse' && e.button !== 0) return;
		if (startsOnInteractive(e.target)) return;
		start.current = { x: e.clientX, y: e.clientY, id: e.pointerId };
		lock.current = null;
		armed.current = false;
		swiped.current = false;
	};

	const onPointerMove = (e: ReactPointerEvent<HTMLElement>) => {
		const s = start.current;
		if (!s || s.id !== e.pointerId) return;
		const dx = e.clientX - s.x;
		const dy = e.clientY - s.y;
		if (!lock.current) lock.current = lockAxis(dx, dy);
		if (lock.current !== 'h') {
			if (lock.current === 'v') start.current = null;
			return;
		}
		if (e.pointerType === 'mouse' && hasTextSelection(window.getSelection())) {
			reset();
			return;
		}
		if (!e.currentTarget.hasPointerCapture?.(e.pointerId)) e.currentTarget.setPointerCapture?.(e.pointerId);
		const offset = swipeOffset(dx);
		latest.current = offset;
		setDragX(offset);
		const nowArmed = swipeAction(offset) !== null;
		// A light tick where releasing would commit (browsers without vibration support ignore it).
		if (nowArmed && !armed.current) navigator.vibrate?.(8);
		armed.current = nowArmed;
	};

	const onPointerUp = (e: ReactPointerEvent<HTMLElement>) => {
		const s = start.current;
		if (!s || s.id !== e.pointerId) return;
		const action = lock.current === 'h' ? swipeAction(latest.current) : null;
		swiped.current = lock.current === 'h' && latest.current !== 0;
		e.currentTarget.releasePointerCapture?.(e.pointerId);
		reset();
		if (action) onCommit(action);
	};

	const onPointerCancel = (e: ReactPointerEvent<HTMLElement>) => {
		if (start.current?.id !== e.pointerId) return;
		reset();
	};

	/** Stops the click a mouse drag ends with from reaching children after a swipe. */
	const onClickCapture = (e: React.MouseEvent<HTMLElement>) => {
		if (swiped.current) {
			swiped.current = false;
			e.stopPropagation();
		}
	};

	return {
		dragX,
		handlers: { onPointerDown, onPointerMove, onPointerUp, onPointerCancel, onClickCapture },
	};
}
