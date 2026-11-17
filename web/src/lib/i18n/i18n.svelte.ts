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

/**
 * A message kept as key and parameters. Store this instead of translated
 * text, so the message follows a language switch; show it with i18n.m.
 */
export interface Message {
  key: MessageKey;
  params?: Params;
}

export function message(key: MessageKey, params?: Params): Message {
  return params === undefined ? { key } : { key, params };
}

class I18n {
  locale = $state<Locale>(DEFAULT_LOCALE);

  /** Reactive: re-evaluates in templates when locale changes. */
  t = (key: MessageKey, params?: Params): string =>
    translate(catalogs, this.locale, DEFAULT_LOCALE, key, params);

  /** Translates a stored Message (reactive like t). */
  m = (msg: Message): string => this.t(msg.key, msg.params);
}

export const i18n = new I18n();
