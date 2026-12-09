import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCornerUpLeft, IconLoader } from '@cove/icons';

import { EmptyState } from '@/components/empty-state';
import { NoFilesDoodle } from '@/components/doodles';
import { GroupedSection } from '@/components/grouped-list';
import { Button } from '@/components/ui/button';
import type { LinkRow } from '@/lib/history-filter';
import { formatLocale } from '@/utils/locale';
import { groupByMonth, linkInitial, linkTitle, monthLabel } from './channel-files';

interface Props {
	rows: LinkRow[];
	memberNames?: Record<string, string>;
	scanning: boolean;
	complete: boolean;
	failed: boolean;
	onScanMore: () => void;
	onJump?: (messageId: string) => void;
}

/**
 * The Links tab: every web link shared in the chat, newest first and grouped by month, found by scanning the
 * decrypted history on this device. A row is a favicon-style tile, the title, the domain and who sent it.
 */
export function ChannelLinksList({ rows, memberNames, scanning, complete, failed, onScanMore, onJump }: Props) {
	const { t } = useTranslation();
	const locale = formatLocale();
	const groups = useMemo(() => groupByMonth(rows, (r) => r.message.sent_at), [rows]);
	return (
		<div className="flex min-w-0 flex-col gap-4" data-testid="channel-links">
			{groups.map((g) => (
				<GroupedSection key={g.key} title={monthLabel(g.date, locale)} tone="background">
					{g.items.map((r) => (
						<div key={`${r.message.id}:${r.url}`} data-testid="link-row" className="flex min-w-0 items-center gap-3 py-2.5">
							<span
								aria-hidden
								className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-base font-semibold text-link"
							>
								{linkInitial(r.domain)}
							</span>
							<a
								href={r.url}
								target="_blank"
								rel="noopener noreferrer nofollow"
								title={t('channel.files.links_open')}
								className="min-w-0 flex-1 text-start"
							>
								<span dir="auto" className="align-ui-start block truncate text-sm font-medium text-foreground hover:underline">{linkTitle(r)}</span>
								<span dir="ltr" className="block truncate text-start text-xs text-link">{r.domain}</span>
								<span className="block truncate text-xs text-muted-foreground">
									{memberNames?.[r.message.sender_id] || r.message.sender_id}
									{' · '}
									<bdi dir="ltr">{new Date(r.message.sent_at).toLocaleDateString(locale, { dateStyle: 'medium' })}</bdi>
								</span>
							</a>
							{onJump && (
								<Button
									type="button"
									variant="ghost"
									size="icon"
									className="h-8 w-8 shrink-0 text-muted-foreground"
									aria-label={t('channel.files.links_jump')}
									title={t('channel.files.links_jump')}
									onClick={() => onJump(r.message.id)}
								>
									<IconCornerUpLeft size={15} className="rtl:-scale-x-100" />
								</Button>
							)}
						</div>
					))}
				</GroupedSection>
			))}

			{scanning && (
				<p className="flex items-center gap-2 text-sm text-muted-foreground">
					<IconLoader className="h-4 w-4 animate-spin" />
					{t('channel.files.links_scanning')}
				</p>
			)}
			{failed && <p className="text-sm text-destructive">{t('channel.files.load_failed')}</p>}
			{!scanning && !failed && rows.length === 0 && (
				<EmptyState illustration={NoFilesDoodle} title={t('channel.files.links_empty')} className="py-8" />
			)}
			{!scanning && !complete && !failed && (
				<Button type="button" variant="ghost" size="sm" onClick={onScanMore}>
					{t('channel.files.links_scan_older')}
				</Button>
			)}
		</div>
	);
}
