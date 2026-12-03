/** Reads a blob's bytes; FileReader is the fallback for environments without Blob.arrayBuffer. */
function readBytes(blob: Blob): Promise<ArrayBuffer> {
	if (typeof blob.arrayBuffer === 'function') return blob.arrayBuffer();
	return new Promise((resolve, reject) => {
		const reader = new FileReader();
		reader.onload = () => resolve(reader.result as ArrayBuffer);
		reader.onerror = () => reject(reader.error);
		reader.readAsArrayBuffer(blob);
	});
}

/** Hex SHA-256 of a blob, computed in the browser. */
export async function sha256Hex(blob: Blob): Promise<string> {
	const digest = await crypto.subtle.digest('SHA-256', await readBytes(blob));
	return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('');
}

/** The text of a `.sha256` file in `sha256sum` format ("<hex>  <filename>"), so `sha256sum -c` accepts it. */
export function sha256sumLine(hash: string, filename: string): string {
	return `${hash}  ${filename}\n`;
}
