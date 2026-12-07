import { DEFAULT_LOCALE, isLocale } from '../i18n/i18n.svelte';
import { DEFAULT_THEME, isThemePreference } from '../theme/theme';
import { ADJECTIVE_FORMS, VERB_FORMS, isAdjectiveFormKey, isVerbFormKey } from '../conjugation/forms';
import { SECTIONS, type ConjugationKindSetup, type ConjugationSetup, type MiniExamSetup, type Section, type Settings } from './types';

export const SETTINGS_STORAGE_KEY = 'jlpt.settings';

export const SPRINT_COUNT_MIN = 1;
export const SPRINT_COUNT_MAX = 50;

export const STATS_WINDOW_MIN = 10;
export const STATS_WINDOW_MAX = 500;

/** Highest count per section; vocabulary and grammar count questions, reading and listening units. */
export const MINI_EXAM_LIMITS: Readonly<Record<Section, number>> = { vocabulary: 50, grammar: 50, reading: 10, listening: 10 };

export const AUDIO_PLAYS_MIN = 1;
export const AUDIO_PLAYS_MAX = 9;

/** About 15 minutes, in JLPT order. */
export function standardMiniExam(): MiniExamSetup {
  return { order: ['vocabulary', 'grammar', 'reading', 'listening'], vocabulary: 8, grammar: 8, reading: 1, listening: 3 };
}

export const CONJUGATION_COUNT_MAX = 50;

const LEVELS = ['N5', 'N4', 'N3', 'N2', 'N1'];

/** N5 verbs in the N5 forms; adjectives off, with the N5 forms ready for switching on. */
export function standardConjugation(): ConjugationSetup {
  return {
    verbs: { enabled: true, levels: ['N5'], forms: VERB_FORMS.filter((f) => f.level === 'N5').map((f) => f.key) },
    adjectives: { enabled: false, levels: ['N5'], forms: ADJECTIVE_FORMS.filter((f) => f.level === 'N5').map((f) => f.key) },
    count: 20,
    feedback: 'immediate',
  };
}

export const DEFAULT_SETTINGS: Readonly<Settings> = {
  language: DEFAULT_LOCALE,
  theme: DEFAULT_THEME,
  furigana: true,
  sprintCount: 10,
  statsWindow: 50,
  miniExam: standardMiniExam(),
  audioPlays: 2,
  conjugation: standardConjugation(),
};

/** Non-empty, no duplicates, only allowed values. */
function isSubset<T extends string>(v: unknown, allowed: (s: string) => s is T): v is T[] {
  return Array.isArray(v) && v.length > 0 && new Set(v).size === v.length && v.every((x) => typeof x === 'string' && allowed(x));
}

export function isConjugationCount(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= 1 && (v as number) <= CONJUGATION_COUNT_MAX;
}

/** Like isSubset, but may be empty. */
function isKnown<T extends string>(v: unknown, allowed: (s: string) => s is T): v is T[] {
  return Array.isArray(v) && (v.length === 0 || isSubset(v, allowed));
}

const isLevel = (s: string): s is string => LEVELS.includes(s);

/** A kind's setup with known values; an enabled kind has a level and a form. */
function isKindSetup<K extends string>(v: unknown, isForm: (s: string) => s is K): v is ConjugationKindSetup<K> {
  if (typeof v !== 'object' || v === null) return false;
  const o = v as Record<string, unknown>;
  if (typeof o['enabled'] !== 'boolean' || !isKnown(o['levels'], isLevel) || !isKnown(o['forms'], isForm)) return false;
  return !o['enabled'] || (o['levels'].length > 0 && o['forms'].length > 0);
}

/** Mirrors Conjugation.Validate in internal/settings. */
export function isConjugationSetup(v: unknown): v is ConjugationSetup {
  if (typeof v !== 'object' || v === null) return false;
  const o = v as Record<string, unknown>;
  return (
    isKindSetup(o['verbs'], isVerbFormKey) &&
    isKindSetup(o['adjectives'], isAdjectiveFormKey) &&
    (o['verbs'].enabled || o['adjectives'].enabled) &&
    isConjugationCount(o['count']) &&
    (o['feedback'] === 'immediate' || o['feedback'] === 'end')
  );
}

export function isSprintCount(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= SPRINT_COUNT_MIN && (v as number) <= SPRINT_COUNT_MAX;
}

export function isStatsWindow(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= STATS_WINDOW_MIN && (v as number) <= STATS_WINDOW_MAX;
}

export function isMiniExamCount(section: Section, v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= 0 && (v as number) <= MINI_EXAM_LIMITS[section];
}

export function isAudioPlays(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= AUDIO_PLAYS_MIN && (v as number) <= AUDIO_PLAYS_MAX;
}

/** Every section once. */
export function isSectionOrder(v: unknown): v is Section[] {
  return Array.isArray(v) && v.length === SECTIONS.length && SECTIONS.every((s) => v.includes(s));
}

export function miniExamTotal(m: MiniExamSetup): number {
  return SECTIONS.reduce((sum, s) => sum + m[s], 0);
}

export function isMiniExamSetup(v: unknown): v is MiniExamSetup {
  if (typeof v !== 'object' || v === null) return false;
  const o = v as Record<string, unknown>;
  return (
    isSectionOrder(o['order']) &&
    SECTIONS.every((s) => isMiniExamCount(s, o[s])) &&
    miniExamTotal(o as unknown as MiniExamSetup) > 0
  );
}

export function isSettings(v: unknown): v is Settings {
  if (typeof v !== 'object' || v === null) return false;
  const o = v as Record<string, unknown>;
  return (
    isLocale(o['language']) &&
    isThemePreference(o['theme']) &&
    typeof o['furigana'] === 'boolean' &&
    isSprintCount(o['sprintCount']) &&
    isStatsWindow(o['statsWindow']) &&
    isMiniExamSetup(o['miniExam']) &&
    isAudioPlays(o['audioPlays']) &&
    isConjugationSetup(o['conjugation'])
  );
}

type KeyValueStorage = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>;

/**
 * Settings in browser storage. Server mode keeps settings in settings.yaml
 * and uses this store only to migrate what milestones 1 to 3 stored here.
 * Static mode (PWA) will use it as its settings storage.
 * Invalid or unreadable data falls back to defaults per field; storage
 * errors (private mode, blocked storage) never break the app.
 */
export class LocalSettingsStore {
  readonly #storage: KeyValueStorage | null;

  constructor(storage: KeyValueStorage | null) {
    this.#storage = storage;
  }

  load(): Settings {
    return this.stored() ?? { ...DEFAULT_SETTINGS, miniExam: standardMiniExam(), conjugation: standardConjugation() };
  }

  /** The stored settings, or null if nothing (readable) is stored. */
  stored(): Settings | null {
    let raw: unknown;
    try {
      const text = this.#storage?.getItem(SETTINGS_STORAGE_KEY);
      raw = text ? JSON.parse(text) : undefined;
    } catch {
      raw = undefined;
    }
    if (typeof raw !== 'object' || raw === null) return null;
    const obj = raw as Record<string, unknown>;
    return {
      language: isLocale(obj['language']) ? obj['language'] : DEFAULT_SETTINGS.language,
      theme: isThemePreference(obj['theme']) ? obj['theme'] : DEFAULT_SETTINGS.theme,
      furigana: typeof obj['furigana'] === 'boolean' ? obj['furigana'] : DEFAULT_SETTINGS.furigana,
      sprintCount: isSprintCount(obj['sprintCount']) ? obj['sprintCount'] : DEFAULT_SETTINGS.sprintCount,
      statsWindow: isStatsWindow(obj['statsWindow']) ? obj['statsWindow'] : DEFAULT_SETTINGS.statsWindow,
      miniExam: isMiniExamSetup(obj['miniExam']) ? obj['miniExam'] : standardMiniExam(),
      audioPlays: isAudioPlays(obj['audioPlays']) ? obj['audioPlays'] : DEFAULT_SETTINGS.audioPlays,
      conjugation: isConjugationSetup(obj['conjugation']) ? obj['conjugation'] : standardConjugation(),
    };
  }

  /** Removes the stored settings. */
  clear(): void {
    try {
      this.#storage?.removeItem(SETTINGS_STORAGE_KEY);
    } catch {
      // Nothing to do; the next start tries again.
    }
  }

  save(settings: Settings): void {
    try {
      this.#storage?.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(settings));
    } catch {
      // Not persisted; the in-memory choice still applies for this visit.
    }
  }
}

/** Browser localStorage, or null where access throws. */
export function browserStorage(): KeyValueStorage | null {
  try {
    return globalThis.localStorage ?? null;
  } catch {
    return null;
  }
}
