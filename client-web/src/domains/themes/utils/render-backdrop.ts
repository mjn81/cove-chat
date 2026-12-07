/** What gets baked into a chat background image once, instead of being applied live by CSS on a full-screen layer. */
export interface BackdropBake {
	/** Blur radius in px, 0 to 20. */
	blur: number;
	/** Black overlay strength, 0 to 0.8. */
	dim: number;
}

/** Longest side of the baked picture. A blurred or dimmed backdrop hides detail, so it never needs more. */
const MAX_SIDE = 1600;

type AnyCanvas = HTMLCanvasElement | OffscreenCanvas;
type Ctx2D = CanvasRenderingContext2D | OffscreenCanvasRenderingContext2D;

function makeCanvas(w: number, h: number): AnyCanvas {
	if (typeof OffscreenCanvas !== 'undefined') return new OffscreenCanvas(w, h);
	const c = document.createElement('canvas');
	c.width = w;
	c.height = h;
	return c;
}

function canvasToBlob(canvas: AnyCanvas, type: string, quality: number): Promise<Blob | null> {
	if ('convertToBlob' in canvas) return canvas.convertToBlob({ type, quality }).catch(() => null);
	return new Promise((resolve) => (canvas as HTMLCanvasElement).toBlob(resolve, type, quality));
}

/** True when the 2D context can blur while drawing (everywhere but older Safari). */
function supportsContextFilter(ctx: Ctx2D): boolean {
	return 'filter' in ctx;
}

/**
 * Draws `bitmap` blurred. Where `ctx.filter` exists it blurs natively; elsewhere the picture is scaled down and back
 * up, which smooths it in a similar way. The picture is drawn slightly larger than the canvas so the blur does not
 * fade to transparent at the edges.
 */
function drawBlurred(ctx: Ctx2D, bitmap: ImageBitmap, w: number, h: number, blur: number): void {
	const pad = Math.ceil(blur * 2);
	if (blur <= 0) {
		ctx.drawImage(bitmap, 0, 0, w, h);
		return;
	}
	if (supportsContextFilter(ctx)) {
		(ctx as CanvasRenderingContext2D).filter = `blur(${blur}px)`;
		ctx.drawImage(bitmap, -pad, -pad, w + pad * 2, h + pad * 2);
		(ctx as CanvasRenderingContext2D).filter = 'none';
		return;
	}
	const k = Math.max(2, blur);
	const small = makeCanvas(Math.max(1, Math.round(w / k)), Math.max(1, Math.round(h / k)));
	const sctx = small.getContext('2d') as Ctx2D;
	sctx.imageSmoothingQuality = 'high';
	sctx.drawImage(bitmap, 0, 0, small.width, small.height);
	ctx.imageSmoothingQuality = 'high';
	ctx.drawImage(small as CanvasImageSource, -pad, -pad, w + pad * 2, h + pad * 2);
}

/**
 * Bakes blur and dimming into a background picture, once, so the live layer behind the feed is a plain image: no CSS
 * `filter` on a full-screen element, nothing to repaint on scroll.
 *
 * @param source The picture as it is stored in the theme.
 * @param bake The effects to apply.
 * @returns A new picture, or `source` itself when there is nothing to bake or the engine cannot do it.
 */
export async function renderBackdrop(source: Blob, bake: BackdropBake): Promise<Blob> {
	const blur = Math.max(0, Math.min(20, bake.blur));
	const dim = Math.max(0, Math.min(0.8, bake.dim));
	if (blur === 0 && dim === 0) return source;
	if (typeof createImageBitmap !== 'function') return source;
	try {
		const bitmap = await createImageBitmap(source);
		const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
		const w = Math.max(1, Math.round(bitmap.width * scale));
		const h = Math.max(1, Math.round(bitmap.height * scale));
		const canvas = makeCanvas(w, h);
		const ctx = canvas.getContext('2d') as Ctx2D | null;
		if (!ctx) {
			bitmap.close();
			return source;
		}
		drawBlurred(ctx, bitmap, w, h, blur);
		bitmap.close();
		if (dim > 0) {
			// A black veil: pixels of the baked picture, not a theme colour.
			ctx.globalAlpha = dim;
			ctx.fillStyle = '#000';
			ctx.fillRect(0, 0, w, h);
		}
		return (await canvasToBlob(canvas, 'image/webp', 0.86)) ?? (await canvasToBlob(canvas, 'image/jpeg', 0.86)) ?? source;
	} catch {
		return source;
	}
}
