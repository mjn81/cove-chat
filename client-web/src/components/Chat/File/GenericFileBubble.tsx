import React from 'react';
import { Download } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { FileTypeIcon } from '@/domains/uploads/components/file-type-icon';
import { formatBytes } from '@/domains/uploads/utils/upload-format';

interface GenericFileBubbleProps {
	meta: any;
	isDecrypting: boolean;
	progress: number;
	handleDownload: () => void;
	/** When the message was sent (ISO string); shown after the size. */
	sentAt?: string;
}

/** A file that is not a picture, video or audio: a type-coloured document icon with its extension, name, size and date. */
export const GenericFileBubble: React.FC<GenericFileBubbleProps> = ({
	meta,
	isDecrypting,
	progress,
	handleDownload,
	sentAt,
}) => {
	const { t } = useTranslation();
	const name: string = meta.name || t('chat.encrypted_file');
	const date = sentAt ? new Date(sentAt).toLocaleDateString() : '';
	return (
		<div
			className="relative flex items-center gap-3.5 bg-secondary border border-border rounded-xl p-3 w-full hover:bg-accent transition cursor-pointer group overflow-hidden"
			onClick={() => handleDownload()}
			data-testid="generic-file-bubble"
		>
			<FileTypeIcon name={name} type={meta.mime} size={38} className={isDecrypting ? 'animate-pulse' : undefined} />
			<div className="flex flex-col min-w-0 flex-1">
				<bdi dir="auto" className="text-[14px] text-foreground font-medium truncate" title={name}>
					{name}
				</bdi>
				<span className="text-xs text-muted-foreground">
					<bdi dir="ltr">
						{formatBytes(meta.size)}
						{date ? ` · ${date}` : ''}
					</bdi>
				</span>
			</div>
			<button
				type="button"
				aria-hidden
				tabIndex={-1}
				className="text-muted-foreground hover:text-foreground p-1 opacity-0 group-hover:opacity-100 [@media(hover:none)]:opacity-100 [@media(hover:none)]:translate-x-0 translate-x-2 rtl:-translate-x-2 group-hover:translate-x-0 transition-all duration-200"
			>
				<Download size={20} />
			</button>

			{isDecrypting && (
				<div className="absolute bottom-0 start-0 end-0 h-0.5 bg-primary/20 rounded-b-md">
					<div className="h-full bg-primary transition-all" style={{ width: `${progress}%` }} />
				</div>
			)}
		</div>
	);
};
