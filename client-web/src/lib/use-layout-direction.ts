import { resolveDirection, type Direction } from '@/i18n/direction';
import { useAppStore } from '@/store/app.slice';

/** The resolved UI layout direction (the user's setting only, never the language). Re-renders instantly when it changes. */
export function useLayoutDirection(): Direction {
	const choice = useAppStore((s) => s.layoutDirection);
	return resolveDirection(choice);
}
