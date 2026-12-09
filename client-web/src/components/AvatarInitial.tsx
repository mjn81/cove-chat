import { useLayoutEffect, useRef } from 'react';
import './avatar-glyph.css';

/** Arabic, Persian, Urdu... letters (including presentation forms); they need their own optical shift. */
const ARABIC_SCRIPT = /[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF]/;

let measureCtx: CanvasRenderingContext2D | null | undefined;

/**
 * How far (px, down is positive) the ink of `text` has to move so its bounding box, not the font's line box, is centred
 * in the circle. The span is a grid item centred by its box; with `text-box` trimming the box runs from the cap height to
 * the baseline, without it the box is the 1em line. Letters that hang below the baseline (Arabic, Q, Д) or carry marks
 * above the cap height (Ё, Arabic dots) get their own shift. Returns 0 where canvas text metrics are not available.
 */
function glyphShift(span: HTMLElement): number {
	if (measureCtx === undefined) {
		try {
			measureCtx = document.createElement('canvas').getContext('2d');
		} catch {
			measureCtx = null;
		}
	}
	const ctx = measureCtx;
	const text = span.textContent ?? '';
	if (!ctx || !text) return 0;
	const cs = getComputedStyle(span);
	ctx.font = `${cs.fontWeight} ${cs.fontSize} ${cs.fontFamily}`;
	const m = ctx.measureText(text);
	if (!m.actualBoundingBoxAscent && !m.actualBoundingBoxDescent) return 0;
	const hbox = span.getBoundingClientRect().height;
	const size = parseFloat(cs.fontSize);
	const trimmed = typeof CSS !== 'undefined' && CSS.supports?.('text-box', 'trim-both cap alphabetic');
	const baseline = trimmed
		? hbox
		: (size - (m.fontBoundingBoxAscent + m.fontBoundingBoxDescent)) / 2 + m.fontBoundingBoxAscent;
	const inkCentre = baseline - (m.actualBoundingBoxAscent - m.actualBoundingBoxDescent) / 2;
	return hbox / 2 - inkCentre;
}

/**
 * The one round letter avatar: `text` (one or two capitals, a digit, "#") centred by its measured ink, not by the font's
 * line box. Every initial circle in the app goes through this; colour comes from `className` or `color`.
 */
export function AvatarInitial({
	text,
	size,
	color,
	className,
	fontSize: fontSizePx,
}: {
	text: string;
	size: number;
	/** CSS background colour; leave out when `className` carries the colours. */
	color?: string;
	className?: string;
	fontSize?: number;
}) {
	const fontSize = fontSizePx ?? Math.round(size * (text.length > 1 ? 0.38 : 0.44));
	const spanRef = useRef<HTMLSpanElement>(null);
	// Centre the real ink (not the font metrics) once the font is there; the CSS nudge is the fallback until then.
	useLayoutEffect(() => {
		const el = spanRef.current;
		if (!el) return;
		let live = true;
		const apply = () => {
			if (!live) return;
			el.style.translate = '0 0';
			const dy = glyphShift(el);
			el.style.translate = dy ? `0 ${dy.toFixed(2)}px` : '';
		};
		apply();
		void document.fonts?.ready.then(apply);
		return () => {
			live = false;
		};
	}, [text, size, fontSize]);

	return (
		<div
			className={`avatar-glyph rounded-full shrink-0 select-none overflow-hidden font-bold ${className ?? 'text-white'}`}
			data-script={ARABIC_SCRIPT.test(text) ? 'arabic' : undefined}
			style={{
				width: size,
				height: size,
				backgroundColor: color,
				fontSize: `${fontSize}px`,
			}}
		>
			<span ref={spanRef} className="pointer-events-none select-none">{text}</span>
		</div>
	);
}

