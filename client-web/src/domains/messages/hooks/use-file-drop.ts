import { useEffect, useState } from 'react';

import { classifyDrop, dragHasFiles, type DropKind } from '@/domains/uploads/utils/drop-routing';

/** True when the event happened inside a drop zone of its own (a dialog's image card), which handles the drop itself. */
function inOwnZone(e: Event): boolean {
	return e.target instanceof Element && e.target.closest('[data-upload-zone]') !== null;
}

/**
 * Window-wide drag-and-drop for files. `isDragging` drives the full-screen drop overlay and `kind` says which
 * component it shows (the image card for images and videos, the file pill otherwise); dropped files are handed to
 * `onFiles`. Drags of text or links are ignored.
 *
 * @param onFiles - Called with the dropped files.
 */
export function useFileDrop(onFiles: (files: File[]) => void) {
	const [isDragging, setIsDragging] = useState(false);
	const [kind, setKind] = useState<DropKind>('file');
	const [mime, setMime] = useState('');

	useEffect(() => {
		const onDragOver = (e: DragEvent) => {
			if (!dragHasFiles(e.dataTransfer?.types) || inOwnZone(e)) return;
			e.preventDefault();
			setIsDragging(true);
			if (e.dataTransfer?.items) {
				const items = Array.from(e.dataTransfer.items);
				setKind(classifyDrop(items));
				setMime(items.find((i) => i.kind === 'file')?.type ?? '');
			}
		};
		// relatedTarget is null only when the pointer leaves the window itself.
		const onDragLeave = (e: DragEvent) => {
			if (e.relatedTarget === null) setIsDragging(false);
		};
		const onDrop = (e: DragEvent) => {
			if (inOwnZone(e)) return;
			e.preventDefault();
			setIsDragging(false);
			if (e.dataTransfer?.files?.length) onFiles(Array.from(e.dataTransfer.files));
		};

		window.addEventListener('dragover', onDragOver);
		window.addEventListener('dragleave', onDragLeave);
		window.addEventListener('drop', onDrop);
		return () => {
			window.removeEventListener('dragover', onDragOver);
			window.removeEventListener('dragleave', onDragLeave);
			window.removeEventListener('drop', onDrop);
		};
	}, [onFiles]);

	return { isDragging, kind, mime };
}
