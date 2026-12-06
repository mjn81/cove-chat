import { useTranslation } from 'react-i18next';

import { ReportsQueue } from './reports-queue';

/** The server's moderation queue (Settings > Server admin > Reports): reports from every chat. */
export function AdminReportsPanel() {
	const { t } = useTranslation();
	return (
		<div className="space-y-4">
			<p className="text-sm text-muted-foreground">{t('reports.queue.hint_server')}</p>
			<ReportsQueue />
		</div>
	);
}
