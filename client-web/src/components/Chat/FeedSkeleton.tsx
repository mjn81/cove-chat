import { useTranslation } from 'react-i18next';

import { Skeleton } from '@/components/ui/skeleton';

/** Line widths per placeholder row, so the block reads as a conversation and not a grid. */
const ROWS = [
	['w-24', 'w-3/4'],
	['w-32', 'w-1/2', 'w-2/3'],
	['w-20', 'w-5/6'],
	['w-28', 'w-2/5'],
	['w-24', 'w-3/5', 'w-1/2'],
	['w-32', 'w-2/3'],
];

/**
 * Placeholder shown while a channel's first page of history loads, so switching channels never shows a blank feed
 * or the "start of the conversation" text for a chat that is simply not loaded yet.
 */
export function FeedSkeleton() {
	const { t } = useTranslation();
	return (
		<div
			role="status"
			aria-busy="true"
			aria-label={t('common.loading')}
			data-testid="feed-skeleton"
			className="absolute inset-0 z-10 flex flex-col justify-end gap-6 overflow-hidden px-4 py-6"
		>
			{ROWS.map((lines, i) => (
				<div key={i} className="flex items-start gap-3">
					<Skeleton className="h-10 w-10 shrink-0 rounded-full" />
					<div className="flex min-w-0 flex-1 flex-col gap-2 pt-1">
						{lines.map((w, j) => (
							<Skeleton key={j} className={`h-3.5 ${j === 0 ? 'h-4 ' : ''}${w}`} />
						))}
					</div>
				</div>
			))}
		</div>
	);
}
