import { readFileSync, readdirSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

import ar from '@/i18n/locales/ar.json';
import en from '@/i18n/locales/en.json';
import fa from '@/i18n/locales/fa.json';
import ru from '@/i18n/locales/ru.json';
import tr from '@/i18n/locales/tr.json';

const locales: Record<string, unknown> = { en, fa, ar, ru, tr };
const adminDir = resolve(__dirname, '..');

function has(tree: unknown, key: string): boolean {
	let node = tree as Record<string, unknown> | string | undefined;
	for (const part of key.split('.')) {
		if (typeof node !== 'object' || node === null || !(part in node)) return false;
		node = (node as Record<string, unknown>)[part] as Record<string, unknown> | string;
	}
	return typeof node === 'string';
}

function files(): string[] {
	const out: string[] = [];
	for (const sub of ['components', 'utils', 'api']) {
		for (const f of readdirSync(join(adminDir, sub))) {
			if (/^bot-package.*\.tsx?$/.test(f) && !/\.test\./.test(f) && !f.includes('i18n')) out.push(join(adminDir, sub, f));
		}
	}
	return out;
}

/** Every literal key the bot-packages UI passes to t(), plus what its template keys can expand to. */
function usedKeys(): string[] {
	const keys = new Set<string>();
	for (const file of files()) {
		const src = readFileSync(file, 'utf8');
		for (const m of src.matchAll(/['"](admin\.(?:bot_packages|errors|tabs)\.[a-z0-9_.+]+|common\.[a-z_]+)['"]/g)) keys.add(m[1]);
	}
	for (const kind of ['rules', 'wasm', 'rules+wasm']) keys.add(`admin.bot_packages.kind.${kind}`);
	for (const b of ['admin_required', 'code_disabled', 'limit_reached']) keys.add(`admin.bot_packages.blocked.${b}`);
	for (const r of ['crashes', 'timeouts']) {
		keys.add(`admin.bot_packages.status_off_${r}`);
		keys.add(`admin.bot_packages.status_row_${r}`);
	}
	for (const e of ['messages', 'mentions', 'commands', 'member_join', 'reactions', 'schedule']) keys.add(`admin.bot_packages.perm.event.${e}`);
	for (const a of ['send_message', 'react', 'edit_own_messages', 'delete_own_messages', 'manage_pins', 'create_sub_bots']) {
		keys.add(`admin.bot_packages.perm.action.${a}`);
	}
	return [...keys];
}

/** The error keys the server can send for a package (backend/internal/botpkg codes and the API's own). */
function serverErrorKeys(): string[] {
	const keys = new Set<string>();
	try {
		const pkg = readFileSync(resolve(adminDir, '../../../../../backend/internal/botpkg/package.go'), 'utf8');
		for (const m of pkg.matchAll(/Code\w+\s*=\s*"([a-z_]+)"/g)) keys.add(`admin.errors.bot_package_${m[1]}`);
		const api = readFileSync(resolve(adminDir, '../../../../../backend/internal/api/botpkgs.go'), 'utf8');
		for (const m of api.matchAll(/"(admin\.errors\.bot_[a-z_]+)"/g)) keys.add(m[1]);
	} catch {
		// The backend source is not next to the client in every checkout; the literal keys above still run.
	}
	return [...keys];
}

describe('bot packages translations', () => {
	const keys = [...new Set([...usedKeys(), ...serverErrorKeys()])].filter((k) => !k.endsWith('_') && !k.endsWith('.'));

	it('finds the keys the UI uses', () => {
		expect(keys.length).toBeGreaterThan(80);
	});

	for (const [lang, tree] of Object.entries(locales)) {
		it(`${lang} has every key the bot packages UI uses`, () => {
			expect(keys.filter((k) => !has(tree, k))).toEqual([]);
		});
	}

	it('never shows a raw common.back key', () => {
		expect(has(en, 'common.back')).toBe(false);
		for (const file of files()) expect(readFileSync(file, 'utf8')).not.toContain('common.back');
	});
});
