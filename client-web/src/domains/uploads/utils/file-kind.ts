import { resolveMime } from '@/domains/files/utils/audio-mime';

export type FileKind = 'image' | 'video' | 'audio' | 'pdf' | 'doc' | 'sheet' | 'slides' | 'archive' | 'code' | 'text' | 'other';

const BY_EXTENSION: Record<string, FileKind> = {
	pdf: 'pdf',
	doc: 'doc', docx: 'doc', odt: 'doc', rtf: 'doc', pages: 'doc',
	xls: 'sheet', xlsx: 'sheet', ods: 'sheet', csv: 'sheet', numbers: 'sheet',
	ppt: 'slides', pptx: 'slides', odp: 'slides', key: 'slides',
	zip: 'archive', rar: 'archive', '7z': 'archive', tar: 'archive', gz: 'archive', tgz: 'archive', bz2: 'archive', xz: 'archive',
	js: 'code', ts: 'code', tsx: 'code', jsx: 'code', json: 'code', py: 'code', go: 'code', rs: 'code', java: 'code',
	c: 'code', cpp: 'code', h: 'code', cs: 'code', html: 'code', css: 'code', sh: 'code', yml: 'code', yaml: 'code', xml: 'code', sql: 'code',
	txt: 'text', md: 'text', log: 'text',
};

/** The extension after the last dot, lower case, or an empty string. */
export function extensionOf(name: string): string {
	const dot = name.lastIndexOf('.');
	return dot > 0 && dot < name.length - 1 ? name.slice(dot + 1).toLowerCase() : '';
}

/**
 * What a file is, for choosing its icon and its viewer. Audio is recognised by extension too, because systems often
 * report no MIME type for music.
 *
 * @param name - File name.
 * @param type - `File.type` as reported (may be empty).
 */
export function fileKind(name: string, type: string): FileKind {
	const mime = resolveMime(type, name);
	if (mime.startsWith('image/')) return 'image';
	if (mime.startsWith('video/')) return 'video';
	if (mime.startsWith('audio/')) return 'audio';
	if (mime === 'application/pdf') return 'pdf';
	const byExt = BY_EXTENSION[extensionOf(name)];
	if (byExt) return byExt;
	if (mime.startsWith('text/')) return 'text';
	if (/zip|compressed|tar/.test(mime)) return 'archive';
	return 'other';
}

const EXT_BY_MIME: Record<string, string> = {
	'application/pdf': 'pdf',
	'application/zip': 'zip',
	'application/x-zip-compressed': 'zip',
	'application/msword': 'doc',
	'application/vnd.openxmlformats-officedocument.wordprocessingml.document': 'docx',
	'application/vnd.ms-excel': 'xls',
	'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': 'xlsx',
	'application/vnd.ms-powerpoint': 'ppt',
	'application/vnd.openxmlformats-officedocument.presentationml.presentation': 'pptx',
	'text/plain': 'txt',
	'audio/mpeg': 'mp3',
};

/**
 * A file extension for a MIME type, for showing a document icon before the file's name is known (browsers hide names
 * until the drop). Falls back to the subtype, or an empty string.
 */
export function extFromMime(mime: string): string {
	if (EXT_BY_MIME[mime]) return EXT_BY_MIME[mime];
	const sub = mime.split('/')[1] ?? '';
	return /^[a-z0-9]{1,4}$/.test(sub) ? sub : '';
}

/** True for audio files (mp3, m4a, ogg, wav, flac ...), including ones the browser gave no type. */
export function isAudioFile(file: { name: string; type: string }): boolean {
	return fileKind(file.name, file.type) === 'audio';
}

/** The short text on the document icon's badge: the extension, upper case, at most four characters. */
export function badgeLabel(name: string, kind: FileKind): string {
	const ext = extensionOf(name);
	if (ext) return ext.slice(0, 4).toUpperCase();
	return kind === 'other' ? 'FILE' : kind.slice(0, 4).toUpperCase();
}

/** Theme-token class pair for the badge background and text, by kind. Tokens only, so every theme applies. */
export function badgeClass(kind: FileKind): string {
	switch (kind) {
		case 'pdf':
			return 'bg-destructive text-destructive-foreground';
		case 'doc':
			return 'bg-primary text-primary-foreground';
		case 'sheet':
			return 'bg-success text-success-foreground';
		case 'slides':
			return 'bg-warning text-warning-foreground';
		default:
			return 'bg-muted-foreground text-background';
	}
}
