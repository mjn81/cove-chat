import { IconTimer } from '@cove/icons';
import { useTranslation } from 'react-i18next';

import { cn } from '@/lib/utils';
import { formatCountdown, shortLabelKey } from '../utils/slow-mode';
import type { SlowModeState } from '../hooks/use-slow-mode';

/**
 * "Slow mode: 30s" above the composer while the chat is in slow mode, with the wait time next to it while a plain
 * member has to wait. Kept apart from the composer so the composer only mounts it.
 */
export function SlowModeHint({ state, className }: { state: SlowModeState; className?: string }) {
	const { t } = useTranslation();
	if (!state.on) return null;
	return (
		<div
			className={cn('flex items-center gap-1.5 px-1 pb-1 text-xs text-muted-foreground', className)}
			role="status"
			aria-live="polite"
			data-testid="slow-mode-hint"
		>
			<IconTimer size={13} aria-hidden="true" />
			<span>{t('slowMode.hint', { interval: t(shortLabelKey(state.interval)) })}</span>
			{state.waiting && (
				<span className="ms-auto font-medium tabular-nums text-foreground" data-testid="slow-mode-wait">
					{t('slowMode.wait', { time: formatCountdown(state.remaining) })}
				</span>
			)}
		</div>
	);
}
