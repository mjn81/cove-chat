import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';

import en from './locales/en.json';
import fa from './locales/fa.json';
import ar from './locales/ar.json';
import ru from './locales/ru.json';
import tr from './locales/tr.json';
import { readStoredDirection } from './direction';

const resources = {
  en: { translation: en },
  fa: { translation: fa },
  ar: { translation: ar },
  ru: { translation: ru },
  tr: { translation: tr },
};

// Detect saved language preference, fall back to browser language, then 'en'
const savedLang = localStorage.getItem('cove_lang');
const browserLang = navigator.language.split('-')[0];
const defaultLang = savedLang ?? (resources[browserLang as keyof typeof resources] ? browserLang : 'en');

i18n
  .use(initReactI18next)
  .init({
    resources,
    lng: defaultLang,
    fallbackLng: 'en',
    interpolation: { escapeValue: false }, // React already handles XSS
  });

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
