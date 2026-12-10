// @ts-check
import { defineConfig } from 'astro/config';
import react from '@astrojs/react';
import sitemap from '@astrojs/sitemap';
import starlight from '@astrojs/starlight';
import { translated } from './src/lib/translated-docs.mjs';

// Production lives at https://covechat.dev (GitHub Pages custom domain, see public/CNAME). Override with SITE_URL / SITE_BASE for previews (for example a project path like /cove-chat).
const site = process.env.SITE_URL || 'https://covechat.dev';
const base = process.env.SITE_BASE || '/';
// `base` without its trailing slash, for asset paths ('' at the root, '/cove-chat' for a project page).
const prefix = base.replace(/\/$/, '');

/**
 * Untranslated fa/ar/ru/tr docs pages are English fallbacks (noindex), so they stay out of the sitemap.
 * @param {string} page
 */
function inSitemap(page) {
  // Strip the base (with or without a trailing slash) but keep the leading slash the pattern expects.
  const path = new URL(page).pathname.slice(base.replace(/\/$/, '').length);
  const m = path.match(/^\/(fa|ar|ru|tr)\/(docs(?:\/.*)?)$/);
  if (!m) return true;
  const slug = m[2].replace(/\/$/, '');
  // The docs landing is `<lang>/docs/index.mdx`, whose slug is already `docs`.
  return translated[m[1]].has(slug);
}

export default defineConfig({
  site,
  base,
  trailingSlash: 'always',
  integrations: [
    react(),
    sitemap({
      filter: inSitemap,
      // Adds xhtml:link hreflang alternates for the translated landing and docs pages (English is the unprefixed default).
      i18n: { defaultLocale: 'en', locales: { en: 'en', fa: 'fa', ar: 'ar', ru: 'ru', tr: 'tr' } },
    }),
    starlight({
      title: 'Cove',
      description: 'Documentation for Cove, the self-hosted encrypted chat platform.',
      logo: { light: './src/assets/cove-mark.svg', dark: './src/assets/cove-mark-dark.svg', alt: '' },
      favicon: '/favicon.svg',
      routeMiddleware: './src/route-middleware.ts',
      head: [
        { tag: 'link', attrs: { rel: 'apple-touch-icon', href: `${prefix}/apple-touch-icon.png` } },
        { tag: 'link', attrs: { rel: 'manifest', href: `${prefix}/manifest.webmanifest` } },
        { tag: 'meta', attrs: { name: 'theme-color', content: '#0d131b' } },
      ],
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/cove-suite/cove-chat' }],
      editLink: { baseUrl: 'https://github.com/cove-suite/cove-chat/edit/main/website/' },
      customCss: ['./src/styles/tokens.css', './src/styles/docs.css'],
      components: {
        ThemeSelect: './src/components/docs/ThemeSelect.astro',
      },
      // English lives at the root; fa, ar, ru and tr fall back to English pages (with a notice) until translated.
      defaultLocale: 'root',
      locales: {
        root: { label: 'English', lang: 'en' },
        fa: { label: 'فارسی', lang: 'fa', dir: 'rtl' },
        ar: { label: 'العربية', lang: 'ar', dir: 'rtl' },
        ru: { label: 'Русский', lang: 'ru' },
        tr: { label: 'Türkçe', lang: 'tr' },
      },
      lastUpdated: true,
      sidebar: [
        { label: 'Getting started', translations: { fa: 'شروع کار', ar: 'البدء', ru: 'Начало работы', tr: 'Başlarken' }, items: [{ autogenerate: { directory: 'docs/getting-started' } }] },
        { label: 'Self-hosting', translations: { fa: 'خودمیزبانی', ar: 'الاستضافة الذاتية', ru: 'Свой сервер', tr: 'Kendi sunucunuzda barındırma' }, items: [{ autogenerate: { directory: 'docs/self-hosting' } }] },
        { label: 'Configuration', translations: { fa: 'پیکربندی', ar: 'التهيئة', ru: 'Конфигурация', tr: 'Yapılandırma' }, items: [{ autogenerate: { directory: 'docs/configuration' } }] },
        { label: 'Administration', translations: { fa: 'مدیریت', ar: 'الإدارة', ru: 'Администрирование', tr: 'Yönetim' }, items: [{ autogenerate: { directory: 'docs/administration' } }] },
        { label: 'Security', translations: { fa: 'امنیت', ar: 'الأمان', ru: 'Безопасность', tr: 'Güvenlik' }, items: [{ autogenerate: { directory: 'docs/security' } }] },
        { label: 'Clients', translations: { fa: 'کلاینت‌ها', ar: 'العملاء', ru: 'Клиенты', tr: 'İstemciler' }, items: [{ autogenerate: { directory: 'docs/clients' } }] },
        { label: 'API', translations: { fa: 'API', ar: 'API', ru: 'API', tr: 'API' }, items: [{ autogenerate: { directory: 'docs/api' } }] },
        { label: 'Contributing', translations: { fa: 'مشارکت', ar: 'المساهمة', ru: 'Участие в разработке', tr: 'Katkıda bulunma' }, items: [{ autogenerate: { directory: 'docs/contributing' } }] },
        { label: 'Reference', translations: { fa: 'مرجع', ar: 'مرجع', ru: 'Справочник', tr: 'Referans' }, items: [{ autogenerate: { directory: 'docs/reference' } }] },
      ],
    }),
  ],
});
