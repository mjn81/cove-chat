import { Globe } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { cn } from '@/lib/utils';

/** Marks a person or a conversation as being on another server, naming it. */
export function RemoteBadge({ domain, className }: { domain: string; className?: string }) {
	const { t } = useTranslation();
	return (
		<span
			className={cn(
				'inline-flex max-w-40 shrink-0 items-center gap-1 rounded bg-muted px-1 align-middle text-[10px] font-medium text-muted-foreground',
				className,
			)}
			title={t('federation.badge_title', { domain })}
		>
			<Globe size={10} className="shrink-0" aria-hidden />
			<span className="truncate" dir="ltr">
				{domain}
			</span>
		</span>
	);
}
