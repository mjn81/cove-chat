import { existsSync, readdirSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

/**
 * Slugs (e.g. 'docs/getting-started/quick-start') that have a real translation under src/content/docs/<lang>.
 * Shared by astro.config.mjs (sitemap) and the docs route middleware (hreflang), so both agree on which
 * pages are real translations and which are English fallbacks.
 * @param {string} lang
 * @returns {Set<string>}
 */
export function translatedSlugs(lang) {
  const dir = join('src/content/docs', lang);
  /** @type {Set<string>} */
  const out = new Set();
  /** @param {string} d */
  const walk = (d) => {
    if (!existsSync(d)) return;
    for (const name of readdirSync(d)) {
      const p = join(d, name);
      if (statSync(p).isDirectory()) walk(p);
      else out.add(relative(dir, p).replaceAll('\\', '/').replace(/\.(mdx?|markdown)$/, '').replace(/\/index$/, ''));
    }
  };
  walk(dir);
  return out;
}

/** @type {Record<string, Set<string>>} */
export const translated = {
  fa: translatedSlugs('fa'),
  ar: translatedSlugs('ar'),
  ru: translatedSlugs('ru'),
  tr: translatedSlugs('tr'),
};
