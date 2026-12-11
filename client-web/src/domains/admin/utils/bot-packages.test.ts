import { describe, expect, it } from 'vitest';

import type { BotPackageSetting, BotPermissions } from '../types/bot-packages.types';
import {
	buildPackageConfig,
	currentValues,
	diffIsEmpty,
	firstMissing,
	formatBytes,
	isPackageFile,
	readsMessages,
	secretState,
	storagePercent,
} from './bot-packages';

const perm = (over: Partial<BotPermissions> = {}): BotPermissions => ({ events: [], actions: [], network_allow: [], storage_kb: 0, ...over });
const setting = (over: Partial<BotPackageSetting>): BotPackageSetting => ({
	key: 'k',
	type: 'string',
	label: 'K',
	secret: false,
	has_value: false,
	...over,
});

describe('bot packages', () => {
	it('accepts only .covebot files', () => {
		expect(isPackageFile({ name: 'echo.covebot' })).toBe(true);
		expect(isPackageFile({ name: 'ECHO.COVEBOT' })).toBe(true);
		expect(isPackageFile({ name: 'echo.zip' })).toBe(false);
	});

	it('knows when a bot reads messages', () => {
		expect(readsMessages(perm({ events: ['commands'] }))).toBe(true);
		expect(readsMessages(perm({ events: ['schedule'], actions: ['send_message'] }))).toBe(false);
	});

	it('treats a missing or empty diff as no change', () => {
		expect(diffIsEmpty(undefined)).toBe(true);
		expect(diffIsEmpty({ events: [], actions: [], network_allow: [], storage_kb: 0 })).toBe(true);
		expect(diffIsEmpty({ events: [], actions: [], network_allow: ['api.example.com'], storage_kb: 0 })).toBe(false);
	});

	it('keeps a secret that was left empty, and sends one that was typed', () => {
		const settings = [setting({ key: 'name' }), setting({ key: 'token', secret: true, has_value: true })];
		expect(buildPackageConfig(settings, { name: 'x', token: '' }, 'configure')).toEqual({ name: 'x' });
		expect(buildPackageConfig(settings, { name: '', token: 'abc' }, 'configure')).toEqual({ name: '', token: 'abc' });
	});

	it('does not call a stored secret missing', () => {
		const required = setting({ key: 'token', secret: true, required: true });
		expect(firstMissing([required], { token: '' })?.key).toBe('token');
		expect(firstMissing([{ ...required, has_value: true }], { token: '' })).toBeUndefined();
	});

	it('never shows a secret value', () => {
		const settings = [setting({ key: 'a', value: 'one', has_value: true }), setting({ key: 't', secret: true, value: 'x', has_value: true })];
		expect(currentValues(settings)).toEqual({ a: 'one' });
		expect(secretState(settings)).toEqual({ t: true });
	});

	it('formats sizes and storage use', () => {
		expect(formatBytes(512)).toBe('512 B');
		expect(formatBytes(4096)).toBe('4 KB');
		expect(storagePercent({ storage_bytes: 512 } as never, 1024)).toBe(50);
		expect(storagePercent({ storage_bytes: 5000 } as never, 1024)).toBe(100);
		expect(storagePercent({ storage_bytes: 1 } as never, 0)).toBe(0);
	});
});
