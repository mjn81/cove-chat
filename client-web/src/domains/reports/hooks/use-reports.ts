import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { APIError, apiCloseReport, apiListReports } from '@/api/client';
import { reportErrorKey, type ReportAction, type ReportStatusFilter } from '../utils/reports';

/** Cache key of every queue: `['reports', channel id or 'server', status]`. The `report_update` event invalidates the prefix. */
export const reportsKey = (channelId: string | undefined, status: ReportStatusFilter) => ['reports', channelId ?? 'server', status] as const;

/** A moderation queue, paged: the whole server's (no channel) or one channel's. */
export function useReportQueue(channelId: string | undefined, status: ReportStatusFilter) {
	return useInfiniteQuery({
		queryKey: reportsKey(channelId, status),
		queryFn: ({ pageParam }) => apiListReports({ channelId }, status, pageParam),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (last) => last.next_cursor || undefined,
	});
}

/** Handles a report; refreshes the queues and tells how it went. */
export function useCloseReport() {
	const { t } = useTranslation();
	const qc = useQueryClient();
	return useMutation({
		mutationFn: (v: { id: string; action: ReportAction; note?: string }) => apiCloseReport(v.id, v.action, v.note),
		onSuccess: () => {
			toast.success(t('reports.queue.done'));
			void qc.invalidateQueries({ queryKey: ['reports'] });
		},
		onError: (err) => {
			toast.error(t(reportErrorKey(err instanceof APIError ? err.code : undefined)));
			void qc.invalidateQueries({ queryKey: ['reports'] });
		},
	});
}
