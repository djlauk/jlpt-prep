import type { LangMap } from '../repository';

export interface LocalizedText {
  lang: string;
  text: string;
}

/** UI language, else the set's default language, else the first entry. */
export function pickLanguage(map: LangMap | undefined, uiLang: string, defaultLang: string): LocalizedText | null {
  if (!map) return null;
  for (const lang of [uiLang, defaultLang]) {
    const text = map[lang];
    if (text !== undefined) return { lang, text };
  }
  const first = Object.entries(map)[0];
  return first ? { lang: first[0], text: first[1] } : null;
}
