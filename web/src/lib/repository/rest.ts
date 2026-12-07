import { LocalDraftStore } from './draft-store';
import { isSettings, LocalSettingsStore } from './settings-store';
import {
  RepositoryError,
  type AdminErrorCode,
  type AnswerEvent,
  type AppInfo,
  type ConjugationEvent,
  type EventLog,
  type ExamList,
  type ExportFile,
  type ImportOptions,
  type ImportPreview,
  type ImportResult,
  type Library,
  type LoadProblem,
  type MediaList,
  type OnConflict,
  type QuestionSet,
  type RawData,
  type RawSet,
  type Repository,
  type RepositoryErrorDetails,
  type SetHeader,
  type Settings,
  type SettingsState,
  type StoredEvent,
  type UploadResult,
  type VerbLists,
  type AdjectiveLists,
} from './types';

export type FetchFn = (input: string, init?: RequestInit) => Promise<Response>;

// Relative URLs: no assumptions about where the app is hosted.
const API = 'api/';

/** Repository backed by the local Go server's REST API. */
export class RestRepository implements Repository {
  readonly #fetch: FetchFn;
  readonly #settings: LocalSettingsStore;
  readonly #drafts: LocalDraftStore;

  constructor(fetchFn: FetchFn, settings: LocalSettingsStore, drafts = new LocalDraftStore(null)) {
    this.#fetch = fetchFn;
    this.#settings = settings;
    this.#drafts = drafts;
  }

  // The running full exam stays in the browser: it belongs to this tab's
  // session, not to the progress data.
  getExamDraft(): Promise<unknown> {
    return Promise.resolve(this.#drafts.load());
  }

  saveExamDraft(draft: unknown): Promise<boolean> {
    return Promise.resolve(this.#drafts.save(draft));
  }

  clearExamDraft(): Promise<void> {
    this.#drafts.clear();
    return Promise.resolve();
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

  async listExams(): Promise<ExamList> {
    const body = await this.#json('exams');
    // The server validated every exam; only the outer shape is checked here.
    const ok =
      isObject(body) &&
      Array.isArray(body['exams']) &&
      body['exams'].every((e) => isObject(e) && typeof e['id'] === 'string' && Array.isArray(e['parts']) && isObject(e['scoring'])) &&
      isProblemList(body['problems']);
    if (!ok) throw new RepositoryError('unexpected response from api/exams');
    return body as unknown as ExamList;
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
    const all = body['events'] as StoredEvent[];
    return {
      events: all.filter((e): e is AnswerEvent => e.mode !== 'conjugation'),
      conjugation: all.filter((e): e is ConjugationEvent => e.mode === 'conjugation'),
      problems: body['problems'] as LoadProblem[],
    };
  }

  async appendEvents(events: StoredEvent[]): Promise<void> {
    await this.#json('events', 'POST', { events });
  }

  async listVerbs(): Promise<VerbLists> {
    const body = await this.#json('verbs');
    // The server validated every verb; only the outer shape is checked here.
    const ok =
      isObject(body) &&
      Array.isArray(body['lists']) &&
      body['lists'].every((l) => isObject(l) && typeof l['id'] === 'string' && Array.isArray(l['verbs'])) &&
      isProblemList(body['problems']);
    if (!ok) throw new RepositoryError('unexpected response from api/verbs');
    return body as unknown as VerbLists;
  }

  async listAdjectives(): Promise<AdjectiveLists> {
    const body = await this.#json('adjectives');
    // As listVerbs: the server validated every adjective.
    const ok =
      isObject(body) &&
      Array.isArray(body['lists']) &&
      body['lists'].every((l) => isObject(l) && typeof l['id'] === 'string' && Array.isArray(l['adjectives'])) &&
      isProblemList(body['problems']);
    if (!ok) throw new RepositoryError('unexpected response from api/adjectives');
    return body as unknown as AdjectiveLists;
  }

  // Admin (server mode). Set and media names are encoded as one path segment.

  async getRawSet(set: string): Promise<RawSet> {
    return asRawSet(await this.#json(adminSet(set)));
  }

  async createSet(name: string, header: SetHeader): Promise<RawSet> {
    return asWriteResult(await this.#json('admin/sets', 'POST', { name, header })).set;
  }

  async updateSetHeader(set: string, revision: string, header: SetHeader): Promise<RawSet> {
    return asWriteResult(await this.#json(adminSet(set), 'PUT', header, revision)).set;
  }

  async deleteSet(set: string, revision: string): Promise<string> {
    const body = await this.#json(adminSet(set), 'DELETE', undefined, revision);
    if (!isObject(body) || typeof body['backup'] !== 'string') throw new RepositoryError('unexpected response from delete set');
    return body['backup'];
  }

  async addQuestion(set: string, revision: string, data: RawData, groupId?: string): Promise<{ set: RawSet; id: string }> {
    const path = groupId ? `${adminSet(set)}/groups/${encodeURIComponent(groupId)}/questions` : `${adminSet(set)}/questions`;
    return asCreated(await this.#json(path, 'POST', data, revision));
  }

  async addGroup(set: string, revision: string, data: RawData): Promise<{ set: RawSet; id: string }> {
    return asCreated(await this.#json(`${adminSet(set)}/groups`, 'POST', data, revision));
  }

  async updateItem(set: string, revision: string, id: string, data: RawData): Promise<RawSet> {
    return asWriteResult(await this.#json(`${adminSet(set)}/items/${encodeURIComponent(id)}`, 'PUT', data, revision)).set;
  }

  async deleteItem(set: string, revision: string, id: string): Promise<RawSet> {
    return asWriteResult(await this.#json(`${adminSet(set)}/items/${encodeURIComponent(id)}`, 'DELETE', undefined, revision)).set;
  }

  async listMedia(): Promise<MediaList> {
    const body = await this.#json('admin/media');
    if (!isObject(body) || !Array.isArray(body['files']) || !Array.isArray(body['unscanned'])) {
      throw new RepositoryError('unexpected response from api/admin/media');
    }
    return body as unknown as MediaList;
  }

  async uploadMedia(file: Blob, name: string, onConflict: OnConflict = ''): Promise<UploadResult> {
    const form = new FormData();
    form.append('name', name);
    if (onConflict) form.append('onConflict', onConflict);
    form.append('file', file, name); // the file part comes last (server reads fields first)
    const body = await this.#json('admin/media', 'POST', form);
    if (!isObject(body) || typeof body['name'] !== 'string' || typeof body['reused'] !== 'boolean') {
      throw new RepositoryError('unexpected response from upload');
    }
    return body as unknown as UploadResult;
  }

  async deleteMedia(name: string): Promise<void> {
    await this.#json('admin/media/' + encodeURIComponent(name), 'DELETE');
  }

  async exportProgress(): Promise<ExportFile> {
    const res = await this.#request('progress/export', 'GET', {});
    return { name: progressExportName(new Date()), data: await res.blob() };
  }

  async resetProgress(): Promise<string | null> {
    const body = await this.#json('progress/reset', 'POST', { confirm: true });
    if (!isObject(body) || typeof body['backup'] !== 'string') throw new RepositoryError('unexpected response from api/progress/reset');
    return body['backup'] === '' ? null : body['backup'];
  }

  async exportSets(sets: string[], format: 'zip' | 'yaml' = 'zip'): Promise<ExportFile> {
    const q = new URLSearchParams(sets.map((s) => ['set', s]));
    if (format === 'yaml') q.set('format', 'yaml');
    const res = await this.#request('admin/export?' + q.toString(), 'GET', {});
    return { name: exportName(sets, format, new Date()), data: await res.blob() };
  }

  async previewImport(file: Blob, name: string): Promise<ImportPreview> {
    const form = new FormData();
    form.append('file', file, name);
    const body = await this.#json('admin/import', 'POST', form);
    const ok =
      isObject(body) &&
      typeof body['token'] === 'string' &&
      Array.isArray(body['items']) &&
      Array.isArray(body['media']) &&
      Array.isArray(body['missingMedia']) &&
      isProblemList(body['problems']) &&
      isProblemList(body['blocked']) &&
      isObject(body['counts']);
    if (!ok) throw new RepositoryError('unexpected response from api/admin/import');
    return body as unknown as ImportPreview;
  }

  async applyImport(token: string, options: ImportOptions): Promise<ImportResult> {
    const body = await this.#json('admin/import/' + encodeURIComponent(token), 'POST', options);
    if (!isObject(body) || !Array.isArray(body['files']) || !Array.isArray(body['media']) || !isObject(body['counts'])) {
      throw new RepositoryError('unexpected response from import');
    }
    return body as unknown as ImportResult;
  }

  async discardImport(token: string): Promise<void> {
    await this.#request('admin/import/' + encodeURIComponent(token), 'DELETE', {});
  }

  async #json(
    path: string,
    method: 'GET' | 'POST' | 'PUT' | 'DELETE' = 'GET',
    body?: unknown,
    revision?: string,
  ): Promise<unknown> {
    const headers: Record<string, string> = { Accept: 'application/json' };
    let payload: BodyInit | null = null;
    if (body instanceof FormData) {
      payload = body; // the browser sets the multipart boundary
    } else if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      payload = JSON.stringify(body);
    }
    if (revision !== undefined) headers['If-Match'] = `"${revision}"`;
    const res = await this.#request(path, method, headers, payload);
    try {
      return await res.json();
    } catch {
      throw new RepositoryError(`api/${path}: invalid JSON`, res.status);
    }
  }

  /** Sends a request; throws RepositoryError unless the response is ok. */
  async #request(path: string, method: string, headers: Record<string, string>, body: BodyInit | null = null): Promise<Response> {
    let res: Response;
    try {
      res = await this.#fetch(API + path, { method, headers, body });
    } catch (err) {
      throw new RepositoryError(`network error: ${err instanceof Error ? err.message : String(err)}`);
    }
    if (!res.ok) throw await httpError(path, res);
    return res;
  }
}

/** File name of an export, as the server names it. */
export function exportName(sets: string[], format: 'zip' | 'yaml', now: Date): string {
  const first = sets[0] ?? 'sets';
  if (format === 'yaml') return first;
  if (sets.length === 1) return first.replace(/\.ya?ml$/, '') + '.zip';
  return `jlpt-sets-${ymd(now)}.zip`;
}

/** File name of a progress export, as the server names it. */
export function progressExportName(now: Date): string {
  return `jlpt-progress-${ymd(now)}.jsonl`;
}

function ymd(d: Date): string {
  return `${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}${String(d.getDate()).padStart(2, '0')}`;
}

function adminSet(set: string): string {
  return 'admin/sets/' + encodeURIComponent(set);
}

/** Builds an error from an HTTP error response, with admin details if present. */
async function httpError(path: string, res: Response): Promise<RepositoryError> {
  const details: RepositoryErrorDetails = {};
  try {
    const body: unknown = await res.json();
    if (isObject(body)) {
      if (typeof body['code'] === 'string') details.code = body['code'] as AdminErrorCode;
      if (typeof body['error'] === 'string') details.serverMessage = body['error'];
      if (isProblemList(body['problems'])) details.problems = body['problems'] as LoadProblem[];
      if (typeof body['suggestion'] === 'string') details.suggestion = body['suggestion'];
    }
  } catch {
    // Not JSON: status only.
  }
  const msg = details.serverMessage ? `api/${path}: ${details.serverMessage}` : `api/${path}: HTTP ${res.status}`;
  return new RepositoryError(msg, res.status, details);
}

function isRawItem(v: unknown): boolean {
  return isObject(v) && typeof v['id'] === 'string' && isObject(v['data']) && typeof v['editable'] === 'boolean' && isProblemList(v['problems']);
}

function asRawSet(v: unknown): RawSet {
  const ok =
    isObject(v) &&
    typeof v['id'] === 'string' &&
    typeof v['revision'] === 'string' &&
    typeof v['editable'] === 'boolean' &&
    isObject(v['header']) &&
    Array.isArray(v['questions']) &&
    v['questions'].every(isRawItem) &&
    Array.isArray(v['groups']) &&
    v['groups'].every((g) => isRawItem(g) && Array.isArray((g as Record<string, unknown>)['questions'])) &&
    isProblemList(v['problems']);
  if (!ok) throw new RepositoryError('unexpected set from api/admin/sets');
  return v as unknown as RawSet;
}

function asWriteResult(v: unknown): { set: RawSet } {
  if (!isObject(v)) throw new RepositoryError('unexpected response from the admin API');
  return { set: asRawSet(v['set']) };
}

function asCreated(v: unknown): { set: RawSet; id: string } {
  const { set } = asWriteResult(v);
  if (!isObject(v) || typeof v['id'] !== 'string') throw new RepositoryError('unexpected response from the admin API');
  return { set, id: v['id'] };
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
