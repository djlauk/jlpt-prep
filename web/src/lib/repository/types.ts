import type { Locale } from '../i18n/i18n.svelte';
import type { ThemePreference } from '../theme/theme';

/** "server": local Go backend, full admin. "static": PWA without backend (later). */
export type Mode = 'server' | 'static';

export interface AppInfo {
  version: string;
  dataDir: string;
  mode: Mode;
}

/** User preferences. Stored in settings.yaml (server) or browser storage (static). */
export interface Settings {
  language: Locale;
  theme: ThemePreference;
}

/**
 * The only way the frontend reaches data. Components never call fetch.
 * Implementations: RestRepository now, IndexedDB-backed later (static mode).
 */
export interface Repository {
  /** Feature detection: is a backend running? Never throws. */
  detectBackend(): Promise<boolean>;
  getInfo(): Promise<AppInfo>;
  getSettings(): Promise<Settings>;
  saveSettings(settings: Settings): Promise<void>;
}

export class RepositoryError extends Error {
  readonly status: number | undefined;

  constructor(message: string, status?: number) {
    super(message);
    this.name = 'RepositoryError';
    this.status = status;
  }
}
