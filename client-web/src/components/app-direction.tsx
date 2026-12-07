import { useLayoutEffect, type ReactNode } from 'react';
import { DirectionProvider } from '@radix-ui/react-direction';

import { useLayoutDirection } from '@/lib/use-layout-direction';

/**
 * Hands the resolved layout direction (user choice, else the language's) to <html dir> and to every Radix primitive (Select, Tabs, Slider, menus, ...), which
 * otherwise keep their LTR default and un-mirror arrow keys, slider fill and popper placement in Arabic, Hebrew
 * and Urdu. Same rule as `ui/scroll-area.tsx`.
 */
export function AppDirection({ children }: { children: ReactNode }) {
	const dir = useLayoutDirection();
	useLayoutEffect(() => {
		document.documentElement.dir = dir;
	}, [dir]);
	return <DirectionProvider dir={dir}>{children}</DirectionProvider>;
}
