/** The title and artist stored in an MP3's ID3v2 tag. */
export interface AudioTags {
	title?: string;
	artist?: string;
}

/** How many leading bytes of a file are enough to hold an ID3v2 tag header and its text frames. */
export const ID3_READ_BYTES = 256 * 1024;

function decodeText(bytes: Uint8Array, encoding: number): string {
	try {
		const label = encoding === 1 ? 'utf-16' : encoding === 2 ? 'utf-16be' : encoding === 3 ? 'utf-8' : 'iso-8859-1';
		let text = new TextDecoder(label).decode(bytes);
		let end = text.length;
		while (end > 0 && text.charCodeAt(end - 1) === 0) end -= 1;
		text = text.slice(0, end);
		return (text.charCodeAt(0) === 0xfeff ? text.slice(1) : text).trim();
	} catch {
		return '';
	}
}

const synchsafe = (b: Uint8Array, i: number) => ((b[i] & 0x7f) << 21) | ((b[i + 1] & 0x7f) << 14) | ((b[i + 2] & 0x7f) << 7) | (b[i + 3] & 0x7f);

/**
 * Reads the title (TIT2) and artist (TPE1) from the start of an MP3 file. Anything else, including other formats and
 * damaged tags, gives an empty result, so callers fall back to the file name.
 *
 * @param bytes - The first bytes of the file (see {@link ID3_READ_BYTES}).
 */
export function parseId3(bytes: Uint8Array): AudioTags {
	if (bytes.length < 10 || bytes[0] !== 0x49 || bytes[1] !== 0x44 || bytes[2] !== 0x33) return {};
	const version = bytes[3];
	if (version < 2 || version > 4) return {};
	const tagEnd = Math.min(bytes.length, 10 + synchsafe(bytes, 6));
	const idLen = version === 2 ? 3 : 4;
	const headLen = version === 2 ? 6 : 10;
	const wantTitle = version === 2 ? 'TT2' : 'TIT2';
	const wantArtist = version === 2 ? 'TP1' : 'TPE1';
	const tags: AudioTags = {};
	let pos = 10;

	while (pos + headLen <= tagEnd) {
		const id = String.fromCharCode(...bytes.subarray(pos, pos + idLen));
		if (!/^[A-Z0-9]+$/.test(id)) break;
		let size: number;
		if (version === 2) size = (bytes[pos + 3] << 16) | (bytes[pos + 4] << 8) | bytes[pos + 5];
		else if (version === 4) size = synchsafe(bytes, pos + 4);
		else size = ((bytes[pos + 4] << 24) | (bytes[pos + 5] << 16) | (bytes[pos + 6] << 8) | bytes[pos + 7]) >>> 0;
		const start = pos + headLen;
		if (size <= 0 || start + size > tagEnd) break;
		if (id === wantTitle || id === wantArtist) {
			const text = decodeText(bytes.subarray(start + 1, start + size), bytes[start]);
			if (text) {
				if (id === wantTitle) tags.title = text;
				else tags.artist = text;
			}
		}
		pos = start + size;
	}
	return tags;
}

/** `Artist - Title` when both exist, the title alone, or the file name without its extension. */
export function audioDisplayTitle(tags: AudioTags, fileName: string): string {
	if (tags.title) return tags.artist ? `${tags.artist} - ${tags.title}` : tags.title;
	const dot = fileName.lastIndexOf('.');
	return dot > 0 ? fileName.slice(0, dot) : fileName;
}
