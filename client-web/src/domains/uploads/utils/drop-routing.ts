/** What the chat-wide drop overlay shows: the image card or the file pill. */
export type DropKind = 'image' | 'file';

/** The part of a `DataTransferItem` the router needs (names are hidden by browsers until the drop). */
export interface DragItemLike {
	kind: string;
	type: string;
}

/**
 * True when the drag carries files (not text or a link), so the overlay does not show for those.
 *
 * @param types - `dataTransfer.types`.
 */
export function dragHasFiles(types: ArrayLike<string> | null | undefined): boolean {
	return !!types && Array.from(types).includes('Files');
}

/**
 * Which component a drop gets. Only images and videos use the image card; any other file, and any mix, uses the
 * file pill. An item with no type is treated as a plain file.
 *
 * @param items - The dragged items' kind and MIME type.
 */
export function classifyDrop(items: ArrayLike<DragItemLike>): DropKind {
	const files = Array.from(items).filter((i) => i.kind === 'file');
	if (files.length === 0) return 'file';
	return files.every((i) => i.type.startsWith('image/') || i.type.startsWith('video/')) ? 'image' : 'file';
}

/** Same routing for dropped `File`s, whose names are known. */
export function classifyFiles(files: ArrayLike<{ type: string }>): DropKind {
	return classifyDrop(Array.from(files).map((f) => ({ kind: 'file', type: f.type })));
}

/** True when the file is an image the editor can open (some systems report no type for HEIC and friends). */
export function isImageFile(file: { type: string; name: string }): boolean {
	return file.type.startsWith('image/') || /\.(jpe?g|png|gif|webp|heic|heif|avif|svg)$/i.test(file.name);
}
