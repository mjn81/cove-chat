/** Scales a width and height down (never up) so the longer side is at most `max`, keeping the aspect ratio. */
export function fitWithin(width: number, height: number, max: number): { width: number; height: number } {
	if (width <= max && height <= max) return { width, height };
	if (width > height) return { width: max, height: Math.max(1, Math.round((height * max) / width)) };
	return { width: Math.max(1, Math.round((width * max) / height)), height: max };
}
