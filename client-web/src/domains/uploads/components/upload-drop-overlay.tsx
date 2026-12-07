import { useRef } from 'react';
import { useTranslation } from 'react-i18next';

import { usePointerOver } from '../hooks/use-pointer-over';
import type { DropKind } from '../utils/drop-routing';
import { extFromMime } from '../utils/file-kind';
import { FileDropPill } from './file-drop-pill';
import { ImageDropCard } from './image-drop-card';

interface Props {
	/** Which component the dragged files get: images and videos the card, everything else the pill. */
	kind: DropKind;
	/** MIME type of the first dragged file; gives the document icon its badge before the name is known. */
	mime?: string;
	/** Name of the chat, shown under the component. */
	target?: string;
	/** Largest accepted file in MB, for the card's hint. */
	maxMB: number;
}

/**
 * The chat-wide overlay shown while files are dragged over the window. It does not catch the drop itself (the
 * window listener does); it only shows the drop component and lights it up as the pointer reaches it.
 */
export const UploadDropOverlay = ({ kind, mime = '', target, maxMB }: Props) => {
	const { t } = useTranslation();
	const slot = useRef<HTMLDivElement>(null);
	const point = usePointerOver(slot, true, kind === 'file' ? 36 : 0);

	return (
		<div
			role="presentation"
			data-testid="upload-drop-overlay"
			className="pointer-events-none fixed inset-0 z-[999] flex flex-col items-center justify-center gap-5 bg-background/75 p-6 backdrop-blur-sm animate-in fade-in duration-200 motion-reduce:duration-100"
		>
			<div ref={slot} className="flex w-full max-w-[448px] justify-center">
				{kind === 'image' ? (
					<ImageDropCard maxMB={maxMB} dragging />
				) : (
					<FileDropPill phase={point?.over ? 'over' : 'idle'} iconName={`file.${extFromMime(mime)}`} hint={t('uploads.release')} />
				)}
			</div>
			{target && <p className="text-[13px] font-medium text-muted-foreground">{t('composer.upload_to', { target })}</p>}
		</div>
	);
};
