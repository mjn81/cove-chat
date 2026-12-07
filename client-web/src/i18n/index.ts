import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';

import en from './locales/en.json';
import fa from './locales/fa.json';
import ar from './locales/ar.json';
import ru from './locales/ru.json';
import tr from './locales/tr.json';
import { languageDirection, RTL_LANGUAGES } from './direction';

// Which languages are naturally RTL lives in ./direction (the single layout-direction source).
export { RTL_LANGUAGES };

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

// <html dir> is owned by AppDirection (user choice, else the language); this only sets a first-paint guess.
document.documentElement.dir = languageDirection(defaultLang);
document.documentElement.lang = defaultLang;
i18n.on('languageChanged', (lang) => {
  document.documentElement.lang = lang;
});
// Saved here so every picker keeps the choice; the browser language is only a default and is not stored.
i18n.on('languageChanged', (lang) => localStorage.setItem('cove_lang', lang));

export default i18n;
