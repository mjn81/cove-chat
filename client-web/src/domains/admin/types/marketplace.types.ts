/** The Bot Marketplace as the admin API returns it (`/api/admin/marketplace`, docs/marketplace.md). */

export type MarketplaceFieldType = 'string' | 'text' | 'number' | 'select' | 'channel' | 'bool';

export interface MarketplaceOption {
	value: string;
	label: string;
}

/** One setting of a marketplace bot. */
export interface MarketplaceField {
	key: string;
	type: MarketplaceFieldType;
	label: string;
	help?: string;
	default?: string | number | boolean;
	required?: boolean;
	options?: MarketplaceOption[];
	min?: number;
	max?: number;
	max_length?: number;
}

export interface MarketplaceTranslation {
	name?: string;
	short?: string;
	long?: string;
	/** Field key (or `key.option` for a select option) to translated label; `key.help` for the help text. */
	config?: Record<string, string>;
}

export type MarketplaceConfigValue = string | number | boolean;
export type MarketplaceConfig = Record<string, MarketplaceConfigValue>;

export interface MarketplaceInstallRef {
	bot_id: string;
	username: string;
	version: string;
	update_available: boolean;
}

export interface MarketplaceItem {
	id: string;
	name: string;
	username: string;
	short: string;
	long: string;
	translations?: Record<string, MarketplaceTranslation>;
	author: string;
	version: string;
	category: string;
	avatar_url: string;
	min_server_version?: string;
	kind: string;
	/** False when this server is older than `min_server_version`. */
	compatible: boolean;
	config: MarketplaceField[];
	commands: { name: string; description: string }[];
	installs: MarketplaceInstallRef[];
}

/** Where the list came from: the site (`remote`), the last good copy (`stale`) or the list shipped with the server. */
export type MarketplaceSource = 'remote' | 'stale' | 'builtin';

export interface MarketplaceList {
	enabled: boolean;
	source: MarketplaceSource;
	/** Why the site's catalog was not used: fetch_failed, bad_signature, no_public_key, invalid_catalog or unsigned. */
	error?: string;
	fetched_at?: string;
	signed: boolean;
	server_version: string;
	categories: string[];
	items: MarketplaceItem[];
}

export interface MarketplaceInstalled {
	bot_id: string;
	username: string;
	marketplace_id: string;
	name: string;
	avatar_url?: string;
	version: string;
	kind: string;
	config: MarketplaceConfig;
	config_schema: MarketplaceField[];
	translations?: Record<string, MarketplaceTranslation>;
	channels: string[];
	latest_version?: string;
	update_available: boolean;
	/** Every member can find and message the bot. */
	listed: boolean;
	installed_at: string;
}
