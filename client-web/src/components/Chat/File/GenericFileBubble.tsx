import React from 'react';
import { FileIcon, Loader2, Download } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { upperForUi } from '@/utils/locale';
import { useBubble, useClaimBubble } from '@/domains/messages/components/bubble-context';

interface GenericFileBubbleProps {
	meta: any;
	isDecrypting: boolean;
	progress: number;
	handleDownload: () => void;
}

export const GenericFileBubble: React.FC<GenericFileBubbleProps> = ({
	meta,
	isDecrypting,
	progress,
	handleDownload,
}) => {
	const { t } = useTranslation();
	const bubble = useBubble();
	useClaimBubble(bubble, 'inline');
	if (bubble) {
		// Inside a bubble the file is plain content: an icon, the name and size, and the time at the bottom corner.
		return (
			<div className="relative flex w-[280px] max-w-full cursor-pointer items-center gap-3 select-none" onClick={() => handleDownload()} data-testid="file-bubble">
				<div className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-full ${bubble.own ? 'bg-message-own-foreground text-message-own' : 'bg-primary text-primary-foreground'}`}>
					{isDecrypting ? <Loader2 size={20} className="animate-spin" /> : <FileIcon size={20} />}
				</div>
				<div className="flex min-w-0 flex-1 flex-col gap-0.5">
					<span className="truncate text-[15px] font-medium leading-5">{meta.name || t('chat.encrypted_file')}</span>
					<span className="flex items-center gap-2 text-[12px] leading-4 opacity-80">
						<span className="min-w-0 truncate"><bdi dir="ltr">{(meta.size / 1024).toFixed(1)} KB</bdi> • {meta.mime.split('/')[1]?.toUpperCase() || upperForUi(t('chat.media.file'))}</span>
						<span className="ms-auto flex shrink-0 items-center gap-1 text-[11px]">{bubble.time}</span>
					</span>
				</div>
				{isDecrypting && (
					<div className="absolute -bottom-1 start-0 end-0 h-0.5 bg-[color-mix(in_srgb,currentColor_20%,transparent)]">
						<div className="h-full bg-current transition-all" style={{ width: `${progress}%` }} />
					</div>
				)}
			</div>
		);
	}
	return (
		<div
			className="relative flex items-center gap-4 bg-secondary border border-border rounded-md p-3 w-full hover:bg-accent transition cursor-pointer group overflow-hidden"
			onClick={() => handleDownload()}
		>
			<div className="w-10 h-10 bg-background rounded flex items-center justify-center text-muted-foreground shrink-0">
				{isDecrypting ? (
					<Loader2 size={20} className="animate-spin text-link" />
				) : (
					<FileIcon size={20} />
				)}
			</div>
			<div className="flex flex-col min-w-0 flex-1">
				<span className="text-[14px] text-foreground font-medium truncate">
					{meta.name || t('chat.encrypted_file')}
				</span>
				<span className="text-xs text-muted-foreground">
					<bdi dir="ltr">{(meta.size / 1024).toFixed(1)} KB</bdi> •{' '}
					{meta.mime.split('/')[1]?.toUpperCase() || upperForUi(t('chat.media.file'))}
				</span>
			</div>
			<button className="text-muted-foreground hover:text-foreground transition p-1 opacity-0 group-hover:opacity-100 [@media(hover:none)]:opacity-100 [@media(hover:none)]:translate-x-0 translate-x-2 rtl:-translate-x-2 group-hover:translate-x-0 transition-all duration-200">
				<Download size={20} />
			</button>

			{isDecrypting && (
				<div className="absolute bottom-0 start-0 end-0 h-0.5 bg-primary/20 rounded-b-md">
					<div
						className="h-full bg-primary transition-all"
						style={{ width: `${progress}%` }}
					/>
				</div>
			)}
		</div>
	);
};
