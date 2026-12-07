import { useEffect, useState } from 'react';
import { dexieThemeStore } from '../api/dexie-theme-store';
import type { ThemeAsset } from '../types/themes.types';
import { renderBackdrop, type BackdropBake } from '../utils/render-backdrop';

/**
 * A blob URL for an image shipped inside an installed theme, revoked when no longer used.
 *
 * @param themeId Id of the installed theme.
 * @param assetPath Archive path of the image (`assets/...`), or `null` to skip.
 * @param bake Blur and dimming to bake into the picture once before it is shown.
 * @param inline The picture itself when it is not in storage (a preview of an unsaved theme).
 * @returns The URL once the image has been read, otherwise `null`.
 */
export function useThemeAssetUrl(themeId: string, assetPath: string | null, bake?: BackdropBake, inline?: ThemeAsset | null): string | null {
	const blur = bake?.blur ?? 0;
	const dim = bake?.dim ?? 0;
	const [url, setUrl] = useState<string | null>(null);
	useEffect(() => {
		if (!assetPath) return;
		let revoked: string | null = null;
		let cancelled = false;
		// A picture that is only in memory (an unsaved theme being previewed) is used as it is; otherwise it is read from storage.
			(inline ? Promise.resolve({ assets: { [assetPath]: inline } }) : dexieThemeStore.get(themeId))
			.then(async (row) => {
				const asset = row?.assets[assetPath];
				if (!asset || cancelled) return;
				const baked = await renderBackdrop(new Blob([asset.bytes as BlobPart], { type: asset.mime }), { blur, dim });
				if (cancelled) return;
				const next = URL.createObjectURL(baked);
				revoked = next;
				setUrl(next);
			})
			.catch(() => setUrl(null));
		return () => {
			cancelled = true;
			if (revoked) URL.revokeObjectURL(revoked);
			setUrl(null);
		};
	}, [themeId, assetPath, blur, dim, inline]);
	return url;
}
