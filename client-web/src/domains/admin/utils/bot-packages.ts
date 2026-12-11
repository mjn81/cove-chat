import type { TFunction } from 'i18next';

import { adminErrorMessage } from './admin-errors';
import type { BotPackageSetting, BotPermissions, BotUsage, PermissionDiff } from '../types/bot-packages.types';
import type { MarketplaceConfig } from '../types/marketplace.types';
import { buildConfig, type MarketplaceDraft } from './marketplace';

/**
 * Display text for a failed package request: the server's stable error key, with what it found wrong (`details.detail`,
 * for example the manifest field) or the version it needs added.
 */
export function packageErrorMessage(t: TFunction, err: unknown): string {
	const base = adminErrorMessage(t, err);
	const details = (err as { data?: { details?: { detail?: string; min_server_version?: string } } } | null)?.data?.details;
	if (details?.min_server_version) return t('admin.bot_packages.needs_newer_server', { version: details.min_server_version });
	return details?.detail ? `${base} (${details.detail})` : base;
}

/** The file the upload accepts. */
export const PACKAGE_EXTENSION = '.covebot';

export function isPackageFile(file: { name: string }): boolean {
	return file.name.toLowerCase().endsWith(PACKAGE_EXTENSION);
}

/** Whether the bot can read what people write: any event that delivers messages, or reactions on them. */
export function readsMessages(perm: BotPermissions): boolean {
	return perm.events.some((e) => e === 'messages' || e === 'mentions' || e === 'commands' || e === 'reactions');
}

export const hasAnyPermission = (perm: BotPermissions): boolean =>
	perm.events.length > 0 || perm.actions.length > 0 || perm.network_allow.length > 0 || perm.storage_kb > 0;

/** Whether a new version asks for nothing beyond what was approved. */
export const diffIsEmpty = (d: PermissionDiff | undefined): boolean =>
	!d || (d.events.length === 0 && d.actions.length === 0 && d.network_allow.length === 0 && d.storage_kb === 0);

/** The values of an installed bot's settings that the server shows (secret ones are never sent). */
export function currentValues(settings: BotPackageSetting[]): MarketplaceConfig {
	const out: MarketplaceConfig = {};
	for (const s of settings) {
		if (!s.secret && s.value !== undefined) out[s.key] = s.value;
	}
	return out;
}

/** Secret settings and whether the bot already holds a value for them. */
export function secretState(settings: BotPackageSetting[]): Record<string, boolean> {
	const out: Record<string, boolean> = {};
	for (const s of settings) if (s.secret) out[s.key] = s.has_value;
	return out;
}

/**
 * The settings to send. Like the marketplace form, but a secret that was left empty is left out, so the value the
 * bot already has is kept.
 */
export function buildPackageConfig(
	settings: BotPackageSetting[],
	draft: MarketplaceDraft,
	mode: 'install' | 'configure',
): MarketplaceConfig {
	const out = buildConfig(settings, draft, mode);
	for (const s of settings) {
		if (s.secret && out[s.key] === '') delete out[s.key];
	}
	return out;
}

/** The required setting that is still empty. A secret the bot already has does not count as empty. */
export function firstMissing(settings: BotPackageSetting[], draft: MarketplaceDraft): BotPackageSetting | undefined {
	return settings.find((s) => {
		if (!s.required || s.type === 'bool') return false;
		if (s.secret && s.has_value) return false;
		return String(draft[s.key] ?? '').trim() === '';
	});
}

/** `1.5 MB`, `12 KB`, `0 B`. */
export function formatBytes(n: number): string {
	if (n < 1024) return `${n} B`;
	if (n < 1024 * 1024) return `${Math.round(n / 1024)} KB`;
	return `${(n / (1024 * 1024)).toFixed(1)} MB`;
}

/** Share of the storage quota in use, 0 to 100. */
export function storagePercent(usage: BotUsage, limitBytes: number): number {
	if (limitBytes <= 0) return 0;
	return Math.min(100, Math.round((usage.storage_bytes / limitBytes) * 100));
}

/** Guest memory in use, in MB (the runtime reports 64 KiB pages). */
export const memoryMB = (usage: BotUsage): number => Math.round((usage.memory_pages * 64) / 1024);
