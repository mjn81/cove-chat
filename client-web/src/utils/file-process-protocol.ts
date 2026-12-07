/** Messages between the page and `file-process.worker.ts`. */
export interface WorkerRequest {
	id: number;
	file: File;
	channelKey: Uint8Array;
	asDocument: boolean;
}

export interface ProcessedFile {
	ciphertext: Uint8Array;
	nonce: Uint8Array;
	thumbnailCipher?: Uint8Array;
	thumbnailNonce?: Uint8Array;
	mimeType: string;
	fileName: string;
	originalSize: number;
	rawBytes: Uint8Array;
}

export type WorkerResponse = { id: number; ok: true; result: ProcessedFile } | { id: number; ok: false; error: string };
