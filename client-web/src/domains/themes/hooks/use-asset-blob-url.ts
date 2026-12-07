import { useEffect, useState } from 'react';
import type { ThemeAsset } from '../types/themes.types';
import { renderBackdrop, type BackdropBake } from '../utils/render-backdrop';

/**
 * A `blob:` URL for image bytes held in memory (an unsaved draft), revoked when the bytes change or the component
 * unmounts.
 *
 * @param asset The image, or `null`.
 * @param bake Blur and dimming to bake into the picture once before it is shown.
 */
export function useAssetBlobUrl(asset: ThemeAsset | null, bake?: BackdropBake): string | null {
	const blur = bake?.blur ?? 0;
	const dim = bake?.dim ?? 0;
	const [url, setUrl] = useState<string | null>(null);
	useEffect(() => {
		if (!asset) return;
		let cancelled = false;
		let created: string | null = null;
		void renderBackdrop(new Blob([asset.bytes as BlobPart], { type: asset.mime }), { blur, dim }).then((baked) => {
			if (cancelled) return;
			created = URL.createObjectURL(baked);
			setUrl(created);
		});
		// An object URL is an external resource that must be created and revoked in step with the bytes.
		return () => {
			cancelled = true;
			if (created) URL.revokeObjectURL(created);
		};
	}, [asset, blur, dim]);
	return asset ? url : null;
}
