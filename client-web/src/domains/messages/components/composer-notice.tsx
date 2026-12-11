import { IconLock } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';

import { BOTTOM_BAR_HEIGHT_CLASS } from '@/lib/layout';
import { cn } from '@/lib/utils';
import type { ComposerRestriction } from '../utils/composer-restriction';

/**
 * Stands in for the composer where the user cannot write: the same bar (fill, hairline, 52px height), no input, and one
 * muted line that says why.
 */
export function ComposerNotice({ reason }: { reason: ComposerRestriction }) {
	const { t } = useTranslation();
	return (
		<div
			data-testid="composer-notice"
			role="status"
			className={cn('relative z-10 flex shrink-0 items-center justify-center gap-2 border-t border-border/50 bg-secondary px-4 text-center text-[13px] text-muted-foreground', BOTTOM_BAR_HEIGHT_CLASS)}
		>
			<IconLock className="size-3.5 shrink-0" aria-hidden="true" />
			<span className="min-w-0 truncate" dir="auto">{t(`composerNotice.${reason}`)}</span>
		</div>
	);
}
