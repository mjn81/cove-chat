import type {
	MarketplaceConfig,
	MarketplaceConfigValue,
	MarketplaceField,
	MarketplaceItem,
	MarketplaceTranslation,
} from '../types/marketplace.types';

/** What the form holds while it is edited: text for every input except switches. */
export type MarketplaceDraft = Record<string, string | boolean>;

/** The language code the catalog's translations are keyed by (`fa-IR` -> `fa`). English is the catalog's own text. */
export function catalogLang(language: string | undefined): string {
	return (language ?? 'en').toLowerCase().split('-')[0] || 'en';
}

/** The entry's translation in the language, if the catalog has one. */
export function translationOf(
	translations: Record<string, MarketplaceTranslation> | undefined,
	language: string | undefined,
): MarketplaceTranslation | undefined {
	return translations?.[catalogLang(language)];
}

export interface LocalizedText {
	name: string;
	short: string;
	long: string;
}

/** Name and descriptions in the language, falling back to the catalog's English per part. */
export function localizedText(item: Pick<MarketplaceItem, 'name' | 'short' | 'long' | 'translations'>, language: string | undefined): LocalizedText {
	const tr = translationOf(item.translations, language);
	return { name: tr?.name || item.name, short: tr?.short || item.short, long: tr?.long || item.long };
}

export const fieldLabel = (f: MarketplaceField, tr?: MarketplaceTranslation) => tr?.config?.[f.key] || f.label;
export const fieldHelp = (f: MarketplaceField, tr?: MarketplaceTranslation) => tr?.config?.[`${f.key}.help`] || f.help || '';
export const optionLabel = (f: MarketplaceField, value: string, tr?: MarketplaceTranslation) =>
	tr?.config?.[`${f.key}.${value}`] || f.options?.find((o) => o.value === value)?.label || value;

/** Whether the entry matches the search text (name, short description, author or category; in the shown language). */
export function matchesQuery(item: MarketplaceItem, query: string, language: string | undefined): boolean {
	const q = query.trim().toLowerCase();
	if (!q) return true;
	const text = localizedText(item, language);
	return [text.name, text.short, item.name, item.username, item.author, item.category].some((s) => s.toLowerCase().includes(q));
}

/** Search and category filter; the catalog's order is kept. */
export function filterItems(items: MarketplaceItem[], query: string, category: string, language: string | undefined): MarketplaceItem[] {
	return items.filter((i) => (category === 'all' || i.category === category) && matchesQuery(i, query, language));
}

/** The form's starting values: the saved config when configuring, otherwise each setting's default. */
export function initialDraft(fields: MarketplaceField[], current?: MarketplaceConfig): MarketplaceDraft {
	const draft: MarketplaceDraft = {};
	for (const f of fields) {
		const v: MarketplaceConfigValue | undefined = current && f.key in current ? current[f.key] : f.default;
		if (f.type === 'bool') draft[f.key] = v === true;
		else draft[f.key] = v === undefined ? '' : String(v);
	}
	return draft;
}

/**
 * Turns the form into the request's config. When installing, empty fields are left out so the server applies the
 * default; when configuring they are sent too (an emptied optional text clears the setting).
 */
export function buildConfig(fields: MarketplaceField[], draft: MarketplaceDraft, mode: 'install' | 'configure'): MarketplaceConfig {
	const out: MarketplaceConfig = {};
	for (const f of fields) {
		const v = draft[f.key];
		if (f.type === 'bool') {
			out[f.key] = v === true;
		} else if (typeof v === 'string') {
			const trimmed = f.type === 'text' ? v : v.trim();
			if (trimmed === '') {
				if (mode === 'configure' && f.type !== 'number' && !f.required) out[f.key] = '';
				continue;
			}
			out[f.key] = f.type === 'number' ? Number(trimmed) : trimmed;
		}
	}
	return out;
}

/** The first required field that is still empty, so the form can say so before asking the server. */
export function missingRequired(fields: MarketplaceField[], draft: MarketplaceDraft): MarketplaceField | undefined {
	return fields.find((f) => f.required && f.type !== 'bool' && String(draft[f.key] ?? '').trim() === '');
}

/** The reason code and setting a refused config names (`details` of `admin.errors.marketplace_config_invalid`). */
export function configErrorDetails(err: unknown): { key: string; reason: string } | undefined {
	const data = (err as { data?: { details?: { key?: string; reason?: string } } } | null)?.data;
	const d = data?.details;
	return d?.key && d.reason ? { key: d.key, reason: d.reason } : undefined;
}

/** `min_server_version` detail of `admin.errors.marketplace_server_too_old`. */
export function minVersionDetail(err: unknown): string | undefined {
	const data = (err as { data?: { details?: { min_server_version?: string } } } | null)?.data;
	return data?.details?.min_server_version;
}
