import { LocalSettingsStore } from './settings-store';
import { RepositoryError, type AppInfo, type Repository, type Settings } from './types';

export type FetchFn = (input: string, init?: RequestInit) => Promise<Response>;

// Relative URLs: no assumptions about where the app is hosted.
const API = 'api/';

/** Repository backed by the local Go server's REST API. */
export class RestRepository implements Repository {
  readonly #fetch: FetchFn;
  readonly #settings: LocalSettingsStore;

  constructor(fetchFn: FetchFn, settings: LocalSettingsStore) {
    this.#fetch = fetchFn;
    this.#settings = settings;
  }

  detectBackend(): Promise<boolean> {
    return detectBackend(this.#fetch);
  }

  async getInfo(): Promise<AppInfo> {
    const body = await this.#getJSON('info');
    if (!isAppInfo(body)) throw new RepositoryError('unexpected response from api/info');
    return body;
  }

  // Settings: browser storage until the settings API exists (see milestone 1 assumptions).
  getSettings(): Promise<Settings> {
    return Promise.resolve(this.#settings.load());
  }

  saveSettings(settings: Settings): Promise<void> {
    this.#settings.save(settings);
    return Promise.resolve();
  }

  async #getJSON(path: string): Promise<unknown> {
    let res: Response;
    try {
      res = await this.#fetch(API + path, { headers: { Accept: 'application/json' } });
    } catch (err) {
      throw new RepositoryError(`network error: ${err instanceof Error ? err.message : String(err)}`);
    }
    if (!res.ok) throw new RepositoryError(`api/${path}: HTTP ${res.status}`, res.status);
    try {
      return await res.json();
    } catch {
      throw new RepositoryError(`api/${path}: invalid JSON`, res.status);
    }
  }
}

function isAppInfo(v: unknown): v is AppInfo {
  if (typeof v !== 'object' || v === null) return false;
  const o = v as Record<string, unknown>;
  return (
    typeof o['version'] === 'string' &&
    typeof o['dataDir'] === 'string' &&
    (o['mode'] === 'server' || o['mode'] === 'static')
  );
}

/**
 * Feature detection: is a backend running? True only if api/health answers
 * {"status":"ok"} within timeoutMs.
 */
export async function detectBackend(fetchFn: FetchFn, timeoutMs = 2000): Promise<boolean> {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), timeoutMs);
  try {
    const res = await fetchFn(API + 'health', { signal: ctrl.signal });
    if (!res.ok) return false;
    const body: unknown = await res.json();
    return typeof body === 'object' && body !== null && (body as Record<string, unknown>)['status'] === 'ok';
  } catch {
    return false;
  } finally {
    clearTimeout(timer);
  }
}
