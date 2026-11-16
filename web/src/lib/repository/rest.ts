import { isSettings, LocalSettingsStore } from './settings-store';
import {
  RepositoryError,
  type AnswerEvent,
  type AppInfo,
  type EventLog,
  type Library,
  type QuestionSet,
  type Repository,
  type Settings,
  type SettingsState,
} from './types';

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
    const body = await this.#json('info');
    if (!isAppInfo(body)) throw new RepositoryError('unexpected response from api/info');
    return body;
  }

  // Settings live in settings.yaml. Milestones 1 to 3 kept them in browser
  // storage: those values are written to the server once if it has no file
  // yet, then removed from the browser.
  async getSettings(): Promise<SettingsState> {
    const state = asSettingsState(await this.#json('settings'), 'settings');
    const legacy = this.#settings.stored();
    if (legacy === null) return state;
    if (state.exists) {
      this.#settings.clear();
      return state;
    }
    try {
      const saved = await this.saveSettings(legacy);
      this.#settings.clear();
      return saved;
    } catch {
      // Kept in the browser; the next start tries again.
      return { ...state, settings: legacy };
    }
  }

  async saveSettings(settings: Settings, options: { overwrite?: boolean } = {}): Promise<SettingsState> {
    const path = options.overwrite ? 'settings?overwrite=true' : 'settings';
    return asSettingsState(await this.#json(path, 'PUT', settings), 'settings');
  }

  async listSets(): Promise<Library> {
    return asLibrary(await this.#json('sets'), 'sets');
  }

  async reload(): Promise<Library> {
    return asLibrary(await this.#json('reload', 'POST'), 'reload');
  }

  async getSet(id: string): Promise<QuestionSet> {
    const path = 'sets/' + encodeURIComponent(id);
    const body = await this.#json(path);
    // The server validated the content; only the outer shape is checked here.
    if (!isObject(body) || typeof body['id'] !== 'string' || !Array.isArray(body['questions']) || !Array.isArray(body['groups'])) {
      throw new RepositoryError(`unexpected response from api/${path}`);
    }
    return body as unknown as QuestionSet;
  }

  mediaUrl(file: string): string {
    return API + 'media/' + encodeURIComponent(file);
  }

  async listEvents(): Promise<EventLog> {
    const body = await this.#json('events');
    // The server validated every event; only the outer shape is checked here.
    if (!isObject(body) || !Array.isArray(body['events']) || !isProblemList(body['problems'])) {
      throw new RepositoryError('unexpected response from api/events');
    }
    return body as unknown as EventLog;
  }

  async appendEvents(events: AnswerEvent[]): Promise<void> {
    await this.#json('events', 'POST', { events });
  }

  async #json(path: string, method: 'GET' | 'POST' | 'PUT' = 'GET', body?: unknown): Promise<unknown> {
    let res: Response;
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (body !== undefined) headers['Content-Type'] = 'application/json';
    try {
      res = await this.#fetch(API + path, {
        method,
        headers,
        body: body === undefined ? null : JSON.stringify(body),
      });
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

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function isAppInfo(v: unknown): v is AppInfo {
  return (
    isObject(v) &&
    typeof v['version'] === 'string' &&
    typeof v['dataDir'] === 'string' &&
    (v['mode'] === 'server' || v['mode'] === 'static')
  );
}

function asLibrary(v: unknown, path: string): Library {
  const ok =
    isObject(v) &&
    typeof v['loadedAt'] === 'string' &&
    Array.isArray(v['sets']) &&
    v['sets'].every((s) => isObject(s) && typeof s['id'] === 'string' && typeof s['questionCount'] === 'number') &&
    isProblemList(v['problems']);
  if (!ok) throw new RepositoryError(`unexpected response from api/${path}`);
  return v as unknown as Library;
}

function asSettingsState(v: unknown, path: string): SettingsState {
  if (!isObject(v) || !isSettings(v['settings']) || typeof v['exists'] !== 'boolean' || !isProblemList(v['problems'])) {
    throw new RepositoryError(`unexpected response from api/${path}`);
  }
  return v as unknown as SettingsState;
}

function isProblemList(v: unknown): boolean {
  return (
    Array.isArray(v) &&
    v.every(
      (p) => isObject(p) && typeof p['file'] === 'string' && typeof p['line'] === 'number' && typeof p['message'] === 'string',
    )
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
    return isObject(body) && body['status'] === 'ok';
  } catch {
    return false;
  } finally {
    clearTimeout(timer);
  }
}
