import { useLayoutEffect, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { DirectionProvider } from '@radix-ui/react-direction';

import { languageDirection } from '@/i18n/direction';
import { useLayoutDirection } from '@/lib/use-layout-direction';
import '@/styles/layout-direction.css';

/**
 * Hands the resolved layout direction (user choice, else the language's) to <html dir> and to every Radix primitive (Select, Tabs, Slider, menus, ...), which
 * otherwise keep their LTR default and un-mirror arrow keys, slider fill and popper placement in Arabic, Hebrew
 * and Urdu. Same rule as `ui/scroll-area.tsx`.
 */
export function AppDirection({ children }: { children: ReactNode }) {
	const dir = useLayoutDirection();
	const { i18n } = useTranslation();
	const mismatch = dir !== languageDirection(i18n.language);
	useLayoutEffect(() => {
		const root = document.documentElement;
		root.dir = dir;
		// Forced against the language: text containers then read by their own content (styles/layout-direction.css).
		root.toggleAttribute('data-layout-mismatch', mismatch);
	}, [dir, mismatch]);
	return <DirectionProvider dir={dir}>{children}</DirectionProvider>;
}
