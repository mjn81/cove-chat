import React from 'react';
import { useTranslation } from 'react-i18next';
import { IconClose, IconLink, IconLoader } from '@cove-suite/icons';

import type { FetchedPage } from '../utils/link-preview-fetch';
import { domainOf } from '@/lib/link-extract';

interface LinkPreviewChipProps {
	url: string;
	status: 'loading' | 'ready';
	page: FetchedPage | null;
	/** Drops the preview for this one message. */
	onRemove: () => void;
}

/** The small chip above the composer input showing which link will get a preview, with an x to leave it out. */
export const LinkPreviewChip: React.FC<LinkPreviewChipProps> = ({ url, status, page, onRemove }) => {
	const { t } = useTranslation();
	const title = page?.title || page?.site || domainOf(url);
	return (
		<div
			className="flex items-center gap-2 border-b border-border/60 px-3 py-1.5 text-xs text-muted-foreground"
			data-testid="link-preview-chip"
		>
			{status === 'loading' ? (
				<IconLoader size={14} className="shrink-0 animate-spin" aria-hidden />
			) : (
				<IconLink size={14} className="shrink-0" aria-hidden />
			)}
			<span className="align-ui-start min-w-0 flex-1 truncate" dir="auto">
				{status === 'loading' ? t('linkPreview.loading') : title}
			</span>
			<button
				type="button"
				onClick={onRemove}
				className="shrink-0 rounded p-0.5 hover:bg-accent hover:text-foreground"
				aria-label={t('linkPreview.remove')}
				title={t('linkPreview.remove')}
			>
				<IconClose size={14} aria-hidden />
			</button>
		</div>
	);
};
