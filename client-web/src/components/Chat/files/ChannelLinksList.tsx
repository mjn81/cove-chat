import { useTranslation } from 'react-i18next';
import { ArrowUpRight, CornerUpLeft, Link2, Loader2 } from 'lucide-react';
import { EmptyState } from '@/components/empty-state';

import { Button } from '@/components/ui/button';
import type { LinkRow } from '@/lib/history-filter';

/** First characters of a message, for the one-line snippet under a link. */
function snippet(text: string): string {
	const flat = text.replace(/\s+/g, ' ').trim();
	return flat.length > 160 ? `${flat.slice(0, 160)}…` : flat;
}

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
 * The Links tab: every web link shared in the chat, newest first, found by scanning the decrypted history on this
 * device. Each row shows the domain, the link, who sent it and when, a snippet of the message, and a jump action.
 */
export function ChannelLinksList({ rows, memberNames, scanning, complete, failed, onScanMore, onJump }: Props) {
	const { t } = useTranslation();
	return (
		<div className="flex min-w-0 flex-col gap-3" data-testid="channel-links">
			{rows.length > 0 && (
				<ul className="divide-y divide-border rounded-lg border border-border bg-card text-sm">
					{rows.map((r) => (
						<li key={`${r.message.id}:${r.url}`} className="flex min-w-0 flex-col gap-1 px-3 py-2">
							<a
								href={r.url}
								target="_blank"
								rel="noopener noreferrer nofollow"
								title={t('channel.files.links_open')}
								className="flex min-w-0 items-center gap-1 font-medium text-foreground hover:underline"
							>
								<span className="truncate">{r.domain}</span>
								<ArrowUpRight size={14} className="shrink-0 rtl:-scale-x-100" />
							</a>
							<a
								href={r.url}
								target="_blank"
								rel="noopener noreferrer nofollow"
								dir="ltr"
								className="truncate text-start text-xs text-primary hover:underline"
							>
								{r.url}
							</a>
							<span className="text-xs text-muted-foreground">
								{memberNames?.[r.message.sender_id] || r.message.sender_id}
								{' · '}
								<bdi dir="ltr">{new Date(r.message.sent_at).toLocaleDateString(undefined, { dateStyle: 'medium' })}</bdi>
							</span>
							{snippet(r.message.text) && (
								<span className="line-clamp-2 break-words text-xs text-muted-foreground">{snippet(r.message.text)}</span>
							)}
							{onJump && (
								<Button
									type="button"
									variant="ghost"
									size="sm"
									className="h-7 w-fit gap-1 px-2 text-xs"
									onClick={() => onJump(r.message.id)}
								>
									<CornerUpLeft size={13} className="rtl:-scale-x-100" />
									{t('channel.files.links_jump')}
								</Button>
							)}
						</li>
					))}
				</ul>
			)}

			{scanning && (
				<p className="flex items-center gap-2 text-sm text-muted-foreground">
					<Loader2 className="h-4 w-4 animate-spin" />
					{t('channel.files.links_scanning')}
				</p>
			)}
			{failed && <p className="text-sm text-destructive">{t('channel.files.load_failed')}</p>}
			{!scanning && !failed && rows.length === 0 && (
				<EmptyState icon={<Link2 />} title={t('channel.files.links_empty')} className="py-8" />
			)}
			{!scanning && !complete && !failed && (
				<Button type="button" variant="ghost" size="sm" onClick={onScanMore}>
					{t('channel.files.links_scan_older')}
				</Button>
			)}
		</div>
	);
}
