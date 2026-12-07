import * as React from 'react';

import { cn } from '@/lib/utils';

/** Geometry of the thumb for a scroller: its height and top offset as fractions of the track (0..1). */
export function thumbGeometry(
	scrollTop: number,
	scrollHeight: number,
	clientHeight: number,
	reverse = false,
): { size: number; offset: number } | null {
	const max = scrollHeight - clientHeight;
	if (max <= 1 || clientHeight <= 0) return null;
	const size = Math.max(clientHeight * 0.08, (clientHeight / scrollHeight) * clientHeight) / clientHeight;
	// A column-reverse scroller counts scrollTop from the bottom (0) up to -max.
	const fromTop = reverse ? max + scrollTop : scrollTop;
	const progress = Math.min(1, Math.max(0, fromTop / max));
	return { size, offset: progress * (1 - size) };
}

interface OverlayScrollbarProps {
	/** The scrolling element. Hide its native scrollbar with the `scrollbar-none` class so rows run edge to edge. */
	scrollRef: React.RefObject<HTMLElement | null>;
	/** True for a `flex-col-reverse` scroller (chat feed), whose scrollTop is 0 at the bottom. */
	reverse?: boolean;
	className?: string;
}

/**
 * A thin scrollbar drawn over the end edge of a scroller instead of beside it. Because the native bar is hidden, the
 * scroller's content (row hover fills, selection bands) spans the full width, like Telegram. The thumb shows while
 * scrolling, fades after a moment, and can be dragged. Place it inside the scroller's `relative` parent.
 */
export function OverlayScrollbar({ scrollRef, reverse = false, className }: OverlayScrollbarProps) {
	const [geo, setGeo] = React.useState<{ size: number; offset: number } | null>(null);
	const [active, setActive] = React.useState(false);
	const [hot, setHot] = React.useState(false);
	const hideTimer = React.useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
	const trackRef = React.useRef<HTMLDivElement>(null);

	const measure = React.useCallback(() => {
		const el = scrollRef.current;
		if (!el) return;
		const next = thumbGeometry(el.scrollTop, el.scrollHeight, el.clientHeight, reverse);
		setGeo((prev) =>
			prev && next && Math.abs(prev.size - next.size) < 0.001 && Math.abs(prev.offset - next.offset) < 0.001 ? prev : next,
		);
	}, [scrollRef, reverse]);

	React.useEffect(() => {
		const el = scrollRef.current;
		if (!el) return;
		const onScroll = () => {
			measure();
			setActive(true);
			clearTimeout(hideTimer.current);
			hideTimer.current = setTimeout(() => setActive(false), 900);
		};
		el.addEventListener('scroll', onScroll, { passive: true });
		const ro = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(measure) : null;
		ro?.observe(el);
		// Content height changes (virtualised rows) do not resize the scroller, so re-measure on a slow tick as well.
		const tick = setInterval(measure, 700);
		measure();
		return () => {
			el.removeEventListener('scroll', onScroll);
			ro?.disconnect();
			clearInterval(tick);
			clearTimeout(hideTimer.current);
		};
	}, [scrollRef, measure]);

	const onThumbPointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
		const el = scrollRef.current;
		const track = trackRef.current;
		if (!el || !track || !geo) return;
		e.preventDefault();
		e.currentTarget.setPointerCapture(e.pointerId);
		const startY = e.clientY;
		const startTop = el.scrollTop;
		const max = el.scrollHeight - el.clientHeight;
		const room = track.clientHeight * (1 - geo.size);
		const move = (ev: PointerEvent) => {
			if (room <= 0) return;
			const delta = ((ev.clientY - startY) / room) * max;
			el.scrollTop = startTop + delta;
		};
		const up = () => {
			window.removeEventListener('pointermove', move);
			window.removeEventListener('pointerup', up);
		};
		window.addEventListener('pointermove', move);
		window.addEventListener('pointerup', up);
	};

	if (!geo) return null;
	const visible = active || hot;
	return (
		<div
			ref={trackRef}
			aria-hidden
			data-overlay-scrollbar
			className={cn('pointer-events-none absolute inset-y-1 end-0.5 z-20 w-2.5', className)}
		>
			<div
				onPointerDown={onThumbPointerDown}
				onPointerEnter={() => setHot(true)}
				onPointerLeave={() => setHot(false)}
				className={cn(
					'pointer-events-auto absolute end-0 w-1.5 rounded-full bg-muted-foreground/45 transition-[opacity,width] duration-200 hover:w-2 hover:bg-muted-foreground/65',
					visible ? 'opacity-100' : 'opacity-0',
				)}
				style={{ height: `${geo.size * 100}%`, top: `${geo.offset * 100}%` }}
			/>
		</div>
	);
}
