import de from './locales/de.json';
import en from './locales/en.json';
import { translate, type Catalog, type Params } from './translate';

export const LOCALES = ['en', 'de'] as const;
export type Locale = (typeof LOCALES)[number];

/** Default and fallback UI language. */
export const DEFAULT_LOCALE: Locale = 'en';

/** Every key of the English catalog. English is the reference. */
export type MessageKey = keyof typeof en;

export const catalogs: Readonly<Record<Locale, Catalog>> = { en, de };

export function isLocale(v: unknown): v is Locale {
  return typeof v === 'string' && (LOCALES as readonly string[]).includes(v);
}

class I18n {
  locale = $state<Locale>(DEFAULT_LOCALE);

  /** Reactive: re-evaluates in templates when locale changes. */
  t = (key: MessageKey, params?: Params): string =>
    translate(catalogs, this.locale, DEFAULT_LOCALE, key, params);
}

export const i18n = new I18n();
