import { useTranslation } from 'react-i18next';
import { resolveDirection, type Direction } from '@/i18n/direction';
import { useAppStore } from '@/store/app.slice';

/** The resolved UI layout direction (user setting + language). Re-renders instantly when either changes. */
export function useLayoutDirection(): Direction {
	const { i18n } = useTranslation();
	const choice = useAppStore((s) => s.layoutDirection);
	return resolveDirection(choice, i18n.language);
}
