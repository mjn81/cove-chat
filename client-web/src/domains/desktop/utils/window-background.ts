import { isWails } from '@/utils/wails';

/** Parses a `--background` token value such as `214 35% 8%` (space separated HSL) into 0-255 RGB, or null. */
export function hslTokenToRgb(value: string): [number, number, number] | null {
	const m = /^\s*(-?[\d.]+)(?:deg)?[\s,]+([\d.]+)%[\s,]+([\d.]+)%\s*$/.exec(value);
	if (!m) return null;
	const h = (((Number(m[1]) % 360) + 360) % 360) / 360;
	const s = Math.min(1, Math.max(0, Number(m[2]) / 100));
	const l = Math.min(1, Math.max(0, Number(m[3]) / 100));
	const q = l < 0.5 ? l * (1 + s) : l + s - l * s;
	const p = 2 * l - q;
	const channel = (t: number) => {
		const x = (t + 1) % 1;
		if (x < 1 / 6) return p + (q - p) * 6 * x;
		if (x < 1 / 2) return q;
		if (x < 2 / 3) return p + (q - p) * (2 / 3 - x) * 6;
		return p;
	};
	return [channel(h + 1 / 3), channel(h), channel(h - 1 / 3)].map((v) => Math.round(v * 255)) as [number, number, number];
}

/**
 * Desktop shell only: tells the native window the theme's background colour so it paints that before the web view
 * does on the next start (no dark flash on a light theme) and recolours any gap while resizing.
 */
export function syncDesktopWindowBackground(root: HTMLElement): void {
	if (!isWails()) return;
	const rgb = hslTokenToRgb(getComputedStyle(root).getPropertyValue('--background'));
	if (!rgb) return;
	void import('@/wailsjs/go/main/App')
		.then((m) => m.SetWindowBackground(rgb[0], rgb[1], rgb[2]))
		.catch(() => {});
}
