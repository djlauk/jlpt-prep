import { describe, expect, it } from 'vitest';
import { catalogs, DEFAULT_LOCALE, i18n, isLocale, LOCALES, message } from './i18n.svelte';
import { translate } from './translate';

const test = {
  en: { greet: 'Hello', only_en: 'English only', named: 'Hi {name}, {n} left' },
  de: { greet: 'Hallo', named: 'Hallo {name}, noch {n}' },
};

describe('translate', () => {
  it('uses the requested locale', () => {
    expect(translate(test, 'de', 'en', 'greet')).toBe('Hallo');
  });

  it('falls back to English for missing keys', () => {
    expect(translate(test, 'de', 'en', 'only_en')).toBe('English only');
  });

  it('falls back to English for unknown locales', () => {
    expect(translate(test, 'fr', 'en', 'greet')).toBe('Hello');
  });

  it('returns the key when no catalog has it', () => {
    expect(translate(test, 'de', 'en', 'nope')).toBe('nope');
  });

  it('fills placeholders and keeps unknown ones', () => {
    expect(translate(test, 'de', 'en', 'named', { name: 'Aki', n: 3 })).toBe('Hallo Aki, noch 3');
    expect(translate(test, 'en', 'en', 'named', { name: 'Aki' })).toBe('Hi Aki, {n} left');
  });
});

describe('catalogs', () => {
  it('default locale is English', () => {
    expect(DEFAULT_LOCALE).toBe('en');
  });

  const enKeys = Object.keys(catalogs.en).sort();
  for (const locale of LOCALES) {
    it(`${locale} has exactly the English keys`, () => {
      expect(Object.keys(catalogs[locale]).sort()).toEqual(enKeys);
    });

    it(`${locale} has no empty texts`, () => {
      for (const [key, text] of Object.entries(catalogs[locale])) {
        expect(text.trim(), key).not.toBe('');
      }
    });
  }

  it('isLocale accepts supported codes only', () => {
    expect(isLocale('de')).toBe(true);
    expect(isLocale('jp')).toBe(false);
    expect(isLocale(null)).toBe(false);
  });
});

describe('message', () => {
  it('is translated when shown, so it follows a language switch', () => {
    const saved = message('admin.saved');
    const deleted = message('admin.media.deleted', { name: 'a.png' });
    expect(saved).toEqual({ key: 'admin.saved' });
    try {
      i18n.locale = 'en';
      expect(i18n.m(saved)).toBe('Saved.');
      const en = i18n.m(deleted);
      i18n.locale = 'de';
      expect(i18n.m(saved)).toBe('Gespeichert.');
      expect(i18n.m(deleted)).not.toBe(en);
      expect(i18n.m(deleted)).toContain('a.png');
    } finally {
      i18n.locale = DEFAULT_LOCALE;
    }
  });
});
