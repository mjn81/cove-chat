import { defineRouteMiddleware } from '@astrojs/starlight/route-data';
import { translated } from './lib/translated-docs.mjs';
import { dict, isLang } from './i18n';

/**
 * Per-page SEO for the docs:
 * - pages that are only an untranslated fallback (English text served under /fa, /ar, /ru or /tr) are kept out of
 *   the index and canonicalised to the English original, so they never compete with it as duplicate content;
 * - hreflang alternates only list real translations (an alternate that is noindex would be ignored or flagged);
 * - every page gets TechArticle + BreadcrumbList structured data, a social image and a branded og:title.
 */
export const onRequest = defineRouteMiddleware((context) => {
  const { starlightRoute } = context.locals;
  const { head, entry, isFallback } = starlightRoute;
  const site = context.site;
  if (!site) return;

  const base = import.meta.env.BASE_URL.replace(/\/$/, '');
  const abs = (p: string) => new URL(p, site).href;
  const image = abs(`${base}/og.png`);

  head.push(
    { tag: 'meta', attrs: { property: 'og:image', content: image } },
    { tag: 'meta', attrs: { property: 'og:image:width', content: '1200' } },
    { tag: 'meta', attrs: { property: 'og:image:height', content: '630' } },
    { tag: 'meta', attrs: { property: 'og:image:type', content: 'image/png' } },
    { tag: 'meta', attrs: { property: 'og:image:alt', content: 'Cove: self-hosted encrypted chat' } },
    { tag: 'meta', attrs: { name: 'twitter:image:alt', content: 'Cove: self-hosted encrypted chat' } },
    { tag: 'meta', attrs: { name: 'twitter:image', content: image } },
    { tag: 'meta', attrs: { name: 'twitter:title', content: `${entry.data.title} | Cove` } },
    { tag: 'meta', attrs: { name: 'twitter:description', content: entry.data.description ?? '' } },
    { tag: 'meta', attrs: { name: 'author', content: 'mjn' } },
  );

  // Starlight writes the bare language code (`tr`); Open Graph wants a territory (`tr_TR`).
  const ogLocale: Record<string, string> = { en: 'en_US', fa: 'fa_IR', ar: 'ar_AR', ru: 'ru_RU', tr: 'tr_TR' };
  for (const tag of head) {
    if (tag.tag !== 'meta') continue;
    if (tag.attrs?.property === 'og:locale') tag.attrs.content = ogLocale[starlightRoute.lang] ?? tag.attrs.content;
    if (tag.attrs?.property === 'og:title') tag.attrs.content = `${entry.data.title} | Cove`;
  }

  // Keep hreflang to pages that exist as real translations; drop the English fallbacks.
  const slug = entry.id.replace(/^(fa|ar|ru|tr)\//, '').replace(/\.(mdx?|markdown)$/, '').replace(/\/index$/, '');
  const keep = (hreflang: string) => hreflang === 'en' || hreflang === 'x-default' || translated[hreflang]?.has(slug);
  for (let i = head.length - 1; i >= 0; i--) {
    const tag = head[i];
    if (tag.tag === 'link' && tag.attrs?.rel === 'alternate' && typeof tag.attrs.hreflang === 'string' && !keep(tag.attrs.hreflang)) {
      head.splice(i, 1);
    }
  }

  if (isFallback) {
    const pathname = context.url.pathname;
    const english = pathname.replace(/^(.*?)\/(fa|ar|ru|tr)\/docs\//, '$1/docs/');
    for (const tag of head) {
      if (tag.tag === 'link' && tag.attrs?.rel === 'canonical') tag.attrs.href = abs(english);
    }
    head.push({ tag: 'meta', attrs: { name: 'robots', content: 'noindex, follow' } });
    return;
  }

  const langPrefix = starlightRoute.lang === 'en' ? '' : `/${starlightRoute.lang}`;
  const docsHome = abs(`${base}${langPrefix}/docs/`);
  const home = abs(`${base}${langPrefix}/`);
  const docsName = isLang(starlightRoute.lang) ? dict(starlightRoute.lang).nav.docs : 'Docs';
  const trail: { name: string; item: string }[] = [{ name: 'Cove', item: home }, { name: docsName, item: docsHome }];
  // The docs landing page is the Docs crumb itself.
  if (new URL(context.url.href).pathname !== new URL(docsHome).pathname) trail.push({ name: entry.data.title, item: context.url.href });

  head.push(
    {
      tag: 'script',
      attrs: { type: 'application/ld+json' },
      content: JSON.stringify({
        '@context': 'https://schema.org',
        '@type': 'TechArticle',
        headline: entry.data.title,
        description: entry.data.description,
        inLanguage: starlightRoute.lang,
        url: context.url.href,
        image,
        author: { '@type': 'Person', name: 'mjn', url: 'https://github.com/mjn81' },
        publisher: { '@type': 'Person', name: 'mjn' },
        isPartOf: { '@type': 'WebSite', name: 'Cove', url: abs(`${base}/`) },
      }),
    },
    {
      tag: 'script',
      attrs: { type: 'application/ld+json' },
      content: JSON.stringify({
        '@context': 'https://schema.org',
        '@type': 'BreadcrumbList',
        itemListElement: trail.map((c, i) => ({ '@type': 'ListItem', position: i + 1, name: c.name, item: c.item })),
      }),
    },
  );
});
