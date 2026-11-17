import { DEFAULT_LOCALE, isLocale } from '../i18n/i18n.svelte';
import { DEFAULT_THEME, isThemePreference } from '../theme/theme';
import type { Settings } from './types';

export const SETTINGS_STORAGE_KEY = 'jlpt.settings';

export const SPRINT_COUNT_MIN = 1;
export const SPRINT_COUNT_MAX = 50;

export const STATS_WINDOW_MIN = 10;
export const STATS_WINDOW_MAX = 500;

export const DEFAULT_SETTINGS: Readonly<Settings> = {
  language: DEFAULT_LOCALE,
  theme: DEFAULT_THEME,
  furigana: true,
  sprintCount: 10,
  statsWindow: 50,
};

export function isSprintCount(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= SPRINT_COUNT_MIN && (v as number) <= SPRINT_COUNT_MAX;
}

export function isStatsWindow(v: unknown): v is number {
  return Number.isInteger(v) && (v as number) >= STATS_WINDOW_MIN && (v as number) <= STATS_WINDOW_MAX;
}

export function isSettings(v: unknown): v is Settings {
  if (typeof v !== 'object' || v === null) return false;
  const o = v as Record<string, unknown>;
  return isLocale(o['language']) && isThemePreference(o['theme']) && typeof o['furigana'] === 'boolean' && isSprintCount(o['sprintCount']) && isStatsWindow(o['statsWindow']);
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
    return this.stored() ?? { ...DEFAULT_SETTINGS };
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
