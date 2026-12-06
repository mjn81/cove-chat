import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { DirectionProvider } from '@radix-ui/react-direction';

import { RTL_LANGUAGES } from '@/i18n';

/**
 * Hands the active language's text direction to every Radix primitive (Select, Tabs, Slider, menus, ...), which
 * otherwise keep their LTR default and un-mirror arrow keys, slider fill and popper placement in Arabic, Hebrew
 * and Urdu. Same rule as `ui/scroll-area.tsx`.
 */
export function AppDirection({ children }: { children: ReactNode }) {
	const { i18n } = useTranslation();
	const dir = RTL_LANGUAGES.has(i18n.language) ? 'rtl' : 'ltr';
	return <DirectionProvider dir={dir}>{children}</DirectionProvider>;
}
