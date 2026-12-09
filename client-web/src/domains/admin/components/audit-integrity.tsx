import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { IconDownload, IconLoader, IconShieldCheck } from '@cove/icons';

import { Button } from '@/components/ui/button';
import { adminAuditExport, adminAuditVerify } from '../api/admin.api';
import type { AuditVerifyResult } from '../types/admin.types';
import { sha256Hex, sha256sumLine } from '../utils/audit-export';

/** Saves a blob through a temporary link; the object URL is revoked right after. */
function downloadBlob(blob: Blob, filename: string) {
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = filename;
	a.click();
	URL.revokeObjectURL(url);
}

/** "Verify chain" and "Export" for the audit log: the server checks its hash chain, and the export is saved with a
 *  `.sha256` file that the browser computed and compared with the checksum the server sent. */
export function AuditIntegrity() {
	const { t } = useTranslation();
	const [busy, setBusy] = useState<'verify' | 'export' | null>(null);
	const [result, setResult] = useState<AuditVerifyResult | null>(null);

	const verify = async () => {
		setBusy('verify');
		try {
			setResult(await adminAuditVerify());
		} catch {
			toast.error(t('admin.audit.verify_failed'));
		} finally {
			setBusy(null);
		}
	};

	const exportLog = async () => {
		setBusy('export');
		try {
			const file = await adminAuditExport();
			const local = await sha256Hex(file.blob);
			if (file.serverSha256 && local !== file.serverSha256) {
				toast.error(t('admin.audit.export_mismatch'));
				return;
			}
			downloadBlob(file.blob, file.filename);
			downloadBlob(
				new Blob([sha256sumLine(local, file.filename)], { type: 'text/plain' }),
				`${file.filename}.sha256`,
			);
			toast.success(t('admin.audit.export_done'));
		} catch {
			toast.error(t('admin.audit.export_failed'));
		} finally {
			setBusy(null);
		}
	};

	let message = '';
	if (result?.ok) message = t('admin.audit.verify_ok', { count: result.entries });
	else if (result?.reason === 'head') message = t('admin.audit.verify_broken_head');
	else if (result) message = t('admin.audit.verify_broken', { id: result.first_broken_id ?? '' });

	return (
		<div className="mb-3 flex flex-wrap items-center gap-2">
			<Button variant="outline" size="sm" disabled={busy !== null} onClick={() => void verify()}>
				{busy === 'verify' ? <IconLoader className="animate-spin" /> : <IconShieldCheck />}
				{t('admin.audit.verify')}
			</Button>
			<Button variant="outline" size="sm" disabled={busy !== null} onClick={() => void exportLog()}>
				{busy === 'export' ? <IconLoader className="animate-spin" /> : <IconDownload />}
				{t('admin.audit.export')}
			</Button>
			{result && (
				<p
					role="status"
					className={result.ok ? 'text-sm text-muted-foreground' : 'text-sm font-medium text-destructive'}
				>
					{message}
				</p>
			)}
		</div>
	);
}
