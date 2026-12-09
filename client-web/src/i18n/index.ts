import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';

import en from './locales/en.json';
import { readStoredDirection } from './direction';

/**
 * English is bundled (it is the fallback for every other language). The other four are loaded on demand: a user needs
 * one of them at most, and together they are more than half a megabyte of JSON that would otherwise be downloaded and
 * parsed on every start.
 */
const lazyLocales: Record<string, () => Promise<{ default: Record<string, unknown> }>> = {
  fa: () => import('./locales/fa.json'),
  ar: () => import('./locales/ar.json'),
  ru: () => import('./locales/ru.json'),
  tr: () => import('./locales/tr.json'),
};

const supported = ['en', ...Object.keys(lazyLocales)];

// Detect saved language preference, fall back to browser language, then 'en'
const savedLang = localStorage.getItem('cove_lang');
const browserLang = navigator.language.split('-')[0];
const defaultLang = savedLang ?? (supported.includes(browserLang) ? browserLang : 'en');

i18n
  .use(initReactI18next)
  .init({
    resources: { en: { translation: en } },
    lng: defaultLang,
    fallbackLng: 'en',
    interpolation: { escapeValue: false }, // React already handles XSS
  });

/** Makes sure the translations of [lng] are in the store (a no-op for English and for one already loaded). */
export async function loadLanguage(lng: string): Promise<void> {
  const base = lng.split('-')[0];
  const load = lazyLocales[base];
  if (!load || i18n.hasResourceBundle(base, 'translation')) return;
  const mod = await load();
  i18n.addResourceBundle(base, 'translation', mod.default, true, true);
}

// Switching language loads its translations first, so every caller keeps awaiting `changeLanguage` as before.
const changeLanguage = i18n.changeLanguage.bind(i18n);
i18n.changeLanguage = async (lng, callback) => {
  if (lng) await loadLanguage(lng);
  return changeLanguage(lng, callback);
};

/**
 * Resolves once the language the app starts in is loaded. The entry points render after it, so there is no flash of
 * English. A failed load leaves English in place.
 */
export const i18nReady: Promise<void> = loadLanguage(defaultLang).catch(() => {});

// <html dir> is the user's layout-direction setting, never the language. AppDirection keeps it in sync afterwards; this
// applies the stored value (default LTR) before first paint so there is no flash.
document.documentElement.dir = readStoredDirection();
document.documentElement.lang = defaultLang;
i18n.on('languageChanged', (lang) => {
  document.documentElement.lang = lang;
});
// Saved here so every picker keeps the choice; the browser language is only a default and is not stored.
i18n.on('languageChanged', (lang) => localStorage.setItem('cove_lang', lang));

export default i18n;
