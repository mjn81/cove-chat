/** Uploaded bots as the admin API returns them (`/api/admin/bot-packages`, docs/design/bot-packages.md). */
import type { MarketplaceConfig, MarketplaceField } from './marketplace.types';

export interface BotPermissions {
	events: string[];
	actions: string[];
	network_allow: string[];
	storage_kb: number;
}

export interface BotLimits {
	call_ms: number;
	memory_mb: number;
	calls_per_minute: number;
	cpu_sec_per_minute: number;
	storage_kb: number;
	http_per_minute: number;
}

/** A setting of the package; `secret` ones never come back with a value. */
export interface BotPackageSetting extends MarketplaceField {
	secret: boolean;
	value?: string | number | boolean;
	has_value: boolean;
}

export interface BotPackageCommand {
	name: string;
	description: string;
}

export interface BotUsage {
	calls: number;
	errors: number;
	timeouts: number;
	dropped: number;
	cpu_ms: number;
	http_calls: number;
	memory_pages: number;
	storage_bytes: number;
	last_call_at?: string;
	last_error?: string;
	last_error_at?: string;
}

export interface BotPackageItem {
	bot_id: string;
	username: string;
	avatar_id?: string;
	package_id: string;
	name: string;
	description: string;
	author: string;
	homepage?: string;
	version: string;
	kind: 'rules' | 'wasm' | 'rules+wasm';
	has_code: boolean;
	signed: boolean;
	enabled: boolean;
	/** Every member can find and message the bot. */
	listed: boolean;
	/** `crashes` or `timeouts` when the server switched the bot off itself. */
	disabled_reason?: string;
	permissions: BotPermissions;
	limits: BotLimits;
	settings: BotPackageSetting[];
	commands: BotPackageCommand[];
	channels: string[];
	usage: BotUsage;
	storage_limit_bytes: number;
	installed_at: string;
	updated_at: string;
}

export interface BotPackagePolicy {
	enabled: boolean;
	code_enabled: boolean;
	/** The caller may install, update and remove bots (admin or owner). Moderators only view them. */
	can_install: boolean;
	can_install_code: boolean;
	max_package_mb: number;
	max_installed: number;
	installed: number;
	require_signature: boolean;
}

export interface BotPackageList {
	policy: BotPackagePolicy;
	items: BotPackageItem[];
}

/** What a new version asks for on top of the approved permissions. */
export interface PermissionDiff {
	events: string[];
	actions: string[];
	network_allow: string[];
	/** The new storage size when it grew, else 0. */
	storage_kb: number;
}

export interface BotPackageExisting {
	bot_id: string;
	username: string;
	version: string;
	is_update: boolean;
	same_version: boolean;
	kind_changed: boolean;
	new_settings: string[];
	permission_diff: PermissionDiff;
}

/** What the admin reviews before installing (`POST /api/admin/bot-packages/inspect`). */
export interface BotPackageInspect {
	package_sha256: string;
	id: string;
	name: string;
	version: string;
	description: string;
	author: string;
	homepage?: string;
	kind: 'rules' | 'wasm' | 'rules+wasm';
	has_code: boolean;
	min_server_version?: string;
	username: string;
	avatar_url?: string;
	permissions: BotPermissions;
	limits: BotLimits;
	settings: BotPackageSetting[];
	commands: BotPackageCommand[];
	signed: boolean;
	signature_present: boolean;
	checksummed: boolean;
	/** Why this account cannot install it: admin_required (owner_required on older servers), code_disabled or limit_reached. */
	blocked?: 'admin_required' | 'owner_required' | 'code_disabled' | 'limit_reached';
	existing?: BotPackageExisting;
}

export interface BotPackageApproval {
	package_sha256: string;
	permissions: BotPermissions;
	settings: MarketplaceConfig;
	channels: string[];
	/** Default true: every member can find and message the bot. */
	listed?: boolean;
	username?: string;
	password?: string;
}

export interface BotLogLine {
	at: string;
	level: string;
	message: string;
}
