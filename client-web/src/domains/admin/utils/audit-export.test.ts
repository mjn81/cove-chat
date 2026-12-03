import { describe, expect, it } from 'vitest';
import { sha256Hex, sha256sumLine } from './audit-export';

describe('audit export helpers', () => {
	it('computes the SHA-256 of a blob', async () => {
		expect(await sha256Hex(new Blob(['abc']))).toBe(
			'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
		);
	});

	it('writes the checksum in sha256sum format', () => {
		expect(sha256sumLine('ab12', 'cove-audit.jsonl')).toBe('ab12  cove-audit.jsonl\n');
	});
});
