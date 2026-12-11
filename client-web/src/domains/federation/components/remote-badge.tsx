import { IconGlobe } from '@cove-suite/icons';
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
			<IconGlobe size={10} className="shrink-0" aria-hidden />
			<span className="truncate" dir="ltr">
				{domain}
			</span>
		</span>
	);
}

/** Marks a channel of this server that people of other servers are in. */
export function SharedBadge({ domains, className }: { domains: string[]; className?: string }) {
	const { t } = useTranslation();
	return (
		<span
			className={cn(
				'inline-flex max-w-full shrink-0 items-center gap-1 rounded bg-muted px-1 align-middle text-[10px] font-medium text-muted-foreground',
				className,
			)}
			title={t('federation.shared_title', { domains: domains.join(', ') })}
		>
			<IconGlobe size={10} className="shrink-0" aria-hidden />
			<span className="truncate">{t('federation.shared_badge', { count: domains.length })}</span>
		</span>
	);
}
