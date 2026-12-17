import { derived, writable } from 'svelte/store';
import es from './es.json';
import ca from './ca.json';
import en from './en.json';
import ja from './ja.json';

const dictionaries: Record<string, Record<string, string>> = { es, ca, en, ja };
export const languages = [
  { code: 'es', label: 'Español' }, { code: 'ca', label: 'Català' },
  { code: 'en', label: 'English' }, { code: 'ja', label: '日本語' }
];
export const locale = writable('es');
export const t = derived(locale, ($locale) => (key: string) =>
  dictionaries[$locale]?.[key] ?? dictionaries.es[key] ?? dictionaries.es.unknown
);

export function initLocale() {
  const stored = localStorage.getItem('lang') || navigator.language.split('-')[0];
  locale.set(stored in dictionaries ? stored : 'es');
  return locale.subscribe((lang) => {
    document.documentElement.lang = lang;
    localStorage.setItem('lang', lang);
  });
}
