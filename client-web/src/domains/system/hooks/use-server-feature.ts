import { useServerCapabilities } from '@/domains/system/api/use-server-capabilities';
import type { ServerFeature } from '@/domains/system/utils/server-features';

/**
 * Whether the server has an optional feature switched on. Every entry point of the feature (buttons, menus, toasts,
 * modals) goes through this one hook, so an admin turning the feature off hides all of it at once. False until the
 * server has answered.
 *
 * @param feature - The feature to check, e.g. `whisper`.
 */
export function useServerFeature(feature: ServerFeature): boolean {
	return useServerCapabilities().supports(feature);
}
