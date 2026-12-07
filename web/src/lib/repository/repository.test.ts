import { describe, expect, it, vi } from 'vitest';
import { createRepository } from './index';
import { detectBackend, exportName, progressExportName, RestRepository, type FetchFn } from './rest';
import { DEFAULT_SETTINGS, isConjugationSetup, LocalSettingsStore, SETTINGS_STORAGE_KEY } from './settings-store';
import { RepositoryError, type Settings } from './types';

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

class MemoryStorage {
  data = new Map<string, string>();
  getItem(k: string) {
    return this.data.get(k) ?? null;
  }
  setItem(k: string, v: string) {
    this.data.set(k, v);
  }
  removeItem(k: string) {
    this.data.delete(k);
  }
}

const info = { version: '1.0.0', dataDir: '/home/me/data', mode: 'server' };

describe('RestRepository.getInfo', () => {
  it('requests a relative URL and returns the info', async () => {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse(info)));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.getInfo()).resolves.toEqual(info);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/info');
  });

  it('throws RepositoryError with status on HTTP errors', async () => {
    const repo = new RestRepository(
      () => Promise.resolve(jsonResponse({ error: 'x' }, 500)),
      new LocalSettingsStore(null),
    );
    await expect(repo.getInfo()).rejects.toMatchObject({ name: 'RepositoryError', status: 500 });
  });

  it('throws RepositoryError on network errors', async () => {
    const repo = new RestRepository(
      () => Promise.reject(new TypeError('Failed to fetch')),
      new LocalSettingsStore(null),
    );
    await expect(repo.getInfo()).rejects.toBeInstanceOf(RepositoryError);
  });

  it('rejects responses with the wrong shape', async () => {
    const repo = new RestRepository(
      () => Promise.resolve(jsonResponse({ version: 1 })),
      new LocalSettingsStore(null),
    );
    await expect(repo.getInfo()).rejects.toBeInstanceOf(RepositoryError);
  });
});

describe('detectBackend', () => {
  it('is true for a healthy backend', async () => {
    await expect(detectBackend(() => Promise.resolve(jsonResponse({ status: 'ok' })))).resolves.toBe(true);
  });

  it('is false on network error, HTTP error, or wrong body', async () => {
    await expect(detectBackend(() => Promise.reject(new TypeError('offline')))).resolves.toBe(false);
    await expect(detectBackend(() => Promise.resolve(jsonResponse({}, 503)))).resolves.toBe(false);
    await expect(detectBackend(() => Promise.resolve(new Response('<html>')))).resolves.toBe(false);
  });

  it('is false when the backend does not answer in time', async () => {
    const hang: FetchFn = (_input, init) =>
      new Promise((_resolve, reject) => {
        init?.signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
      });
    await expect(detectBackend(hang, 10)).resolves.toBe(false);
  });
});

/** A fake settings API: one settings.yaml held in memory. */
class FakeSettingsServer {
  file: Settings | null = null;
  problems: { file: string; line: number; message: string }[] = [];
  failPut = false;
  readonly fetch = vi.fn<FetchFn>((input, init) => {
    const state = () => ({ settings: this.file ?? DEFAULT_SETTINGS, exists: this.file !== null, problems: this.problems });
    if (input === 'api/settings' && (init?.method ?? 'GET') === 'GET') return Promise.resolve(jsonResponse(state()));
    if (input.startsWith('api/settings') && init?.method === 'PUT') {
      if (this.failPut) return Promise.resolve(jsonResponse({ error: 'disk full' }, 500));
      if (this.problems.length > 0 && !input.endsWith('?overwrite=true')) {
        return Promise.resolve(jsonResponse({ error: 'broken', ...state() }, 409));
      }
      this.file = JSON.parse(String(init.body)) as Settings;
      this.problems = [];
      return Promise.resolve(jsonResponse(state()));
    }
    return Promise.resolve(jsonResponse({ error: 'not found' }, 404));
  });
}

const custom: Settings = {
  language: 'de',
  theme: 'dark',
  furigana: false,
  sprintCount: 20,
  statsWindow: 100,
  miniExam: { order: ['listening', 'reading', 'grammar', 'vocabulary'], vocabulary: 5, grammar: 0, reading: 2, listening: 1 },
  audioPlays: 3,
  conjugation: {
    verbs: { enabled: true, levels: ['N4', 'N3'], forms: ['te', 'causative_passive'] },
    adjectives: { enabled: false, levels: ['N5'], forms: ['adj_sou'] },
    count: 30,
    feedback: 'end',
  },
};

describe('RestRepository settings', () => {
  it('reads settings from the server', async () => {
    const server = new FakeSettingsServer();
    server.file = custom;
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(new MemoryStorage()));
    await expect(repo.getSettings()).resolves.toEqual({ settings: custom, exists: true, problems: [] });
  });

  it('saves the full object with PUT and survives a browser change', async () => {
    const server = new FakeSettingsServer();
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(new MemoryStorage()));
    await expect(repo.saveSettings(custom)).resolves.toMatchObject({ settings: custom, exists: true });
    const [url, init] = server.fetch.mock.calls.at(-1) ?? [];
    expect(url).toBe('api/settings');
    expect(init?.method).toBe('PUT');
    expect(JSON.parse(String(init?.body))).toEqual(custom);

    // Another browser: empty storage, same server.
    const other = new RestRepository(server.fetch, new LocalSettingsStore(new MemoryStorage()));
    await expect(other.getSettings()).resolves.toMatchObject({ settings: custom });
  });

  it('reports a broken file and overwrites it only when asked', async () => {
    const server = new FakeSettingsServer();
    server.file = custom;
    server.problems = [{ file: 'settings.yaml', line: 2, message: 'theme must be one of' }];
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(new MemoryStorage()));
    await expect(repo.getSettings()).resolves.toMatchObject({ problems: server.problems });
    await expect(repo.saveSettings(DEFAULT_SETTINGS)).rejects.toMatchObject({ status: 409 });
    expect(server.file).toEqual(custom);
    await expect(repo.saveSettings(DEFAULT_SETTINGS, { overwrite: true })).resolves.toMatchObject({ problems: [] });
    expect(server.fetch.mock.calls.at(-1)?.[0]).toBe('api/settings?overwrite=true');
    expect(server.file).toEqual(DEFAULT_SETTINGS);
  });

  it('rejects malformed settings responses', async () => {
    for (const bad of [
      {},
      { settings: { ...custom, theme: 'neon' }, exists: true, problems: [] },
      { settings: custom, problems: [] },
      { settings: { ...custom, audioPlays: 0 }, exists: true, problems: [] },
      { settings: { ...custom, miniExam: { ...custom.miniExam, reading: 11 } }, exists: true, problems: [] },
      { settings: { ...custom, miniExam: { ...custom.miniExam, order: ['grammar', 'grammar', 'reading', 'listening'] } }, exists: true, problems: [] },
      { settings: { ...custom, miniExam: { ...custom.miniExam, vocabulary: 0, reading: 0, listening: 0 } }, exists: true, problems: [] },
    ]) {
      const repo = new RestRepository(() => Promise.resolve(jsonResponse(bad)), new LocalSettingsStore(null));
      await expect(repo.getSettings()).rejects.toBeInstanceOf(RepositoryError);
    }
  });
});

describe('settings migration from browser storage', () => {
  function legacyStorage(value: unknown): MemoryStorage {
    const storage = new MemoryStorage();
    storage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(value));
    return storage;
  }

  it('writes stored values to the server once, then removes them', async () => {
    const server = new FakeSettingsServer();
    const storage = legacyStorage(custom);
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(storage));
    await expect(repo.getSettings()).resolves.toEqual({ settings: custom, exists: true, problems: [] });
    expect(server.file).toEqual(custom);
    expect(storage.getItem(SETTINGS_STORAGE_KEY)).toBeNull();

    const puts = () => server.fetch.mock.calls.filter(([, init]) => init?.method === 'PUT').length;
    expect(puts()).toBe(1);
    await repo.getSettings();
    expect(puts()).toBe(1);
  });

  it('keeps the server file when one exists and drops the stored values', async () => {
    const server = new FakeSettingsServer();
    server.file = DEFAULT_SETTINGS;
    const storage = legacyStorage(custom);
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(storage));
    await expect(repo.getSettings()).resolves.toMatchObject({ settings: DEFAULT_SETTINGS });
    expect(server.file).toEqual(DEFAULT_SETTINGS);
    expect(storage.getItem(SETTINGS_STORAGE_KEY)).toBeNull();
  });

  it('keeps the stored values when saving fails, to try again next start', async () => {
    const server = new FakeSettingsServer();
    server.failPut = true;
    const storage = legacyStorage(custom);
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(storage));
    await expect(repo.getSettings()).resolves.toMatchObject({ settings: custom, exists: false });
    expect(storage.getItem(SETTINGS_STORAGE_KEY)).not.toBeNull();
  });

  it('migrates valid fields of partly invalid stored data', async () => {
    const server = new FakeSettingsServer();
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(legacyStorage({ theme: 'dark', sprintCount: 99 })));
    await repo.getSettings();
    expect(server.file).toEqual({ ...DEFAULT_SETTINGS, theme: 'dark' });
  });

  it('does nothing without stored values', async () => {
    const server = new FakeSettingsServer();
    const repo = new RestRepository(server.fetch, new LocalSettingsStore(new MemoryStorage()));
    await expect(repo.getSettings()).resolves.toMatchObject({ exists: false });
    expect(server.fetch.mock.calls.every(([, init]) => (init?.method ?? 'GET') === 'GET')).toBe(true);
  });
});

describe('LocalSettingsStore', () => {
  it('falls back to defaults per field for invalid data', () => {
    const storage = new MemoryStorage();
    storage.setItem(
      SETTINGS_STORAGE_KEY,
      JSON.stringify({ language: 'jp', theme: 'dark', furigana: 'no', sprintCount: 0 }),
    );
    expect(new LocalSettingsStore(storage).load()).toEqual({ ...DEFAULT_SETTINGS, theme: 'dark' });
    for (const bad of [51, 2.5, '10']) {
      storage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify({ sprintCount: bad }));
      expect(new LocalSettingsStore(storage).load().sprintCount).toBe(DEFAULT_SETTINGS.sprintCount);
    }
    storage.setItem(SETTINGS_STORAGE_KEY, '{not json');
    expect(new LocalSettingsStore(storage).load()).toEqual(DEFAULT_SETTINGS);
  });

  it('checks the conjugation setup', () => {
    const verbs = { enabled: true, levels: ['N4'], forms: ['te'] };
    const adjectives = { enabled: false, levels: [], forms: [] };
    const ok = { verbs, adjectives, count: 5, feedback: 'end' };
    expect(isConjugationSetup(ok)).toBe(true);
    // Adjectives only (verbs disabled, keeping or lacking their setup), both.
    const adjOn = { enabled: true, levels: ['N5'], forms: ['adj_te', 'adj_sa'] };
    expect(isConjugationSetup({ ...ok, verbs: { ...verbs, enabled: false }, adjectives: adjOn })).toBe(true);
    expect(isConjugationSetup({ ...ok, verbs: { enabled: false, levels: [], forms: [] }, adjectives: adjOn })).toBe(true);
    expect(isConjugationSetup({ ...ok, adjectives: adjOn })).toBe(true);
    for (const bad of [
      { ...ok, verbs: { ...verbs, levels: [] } },
      { ...ok, verbs: { ...verbs, levels: ['N6'] } },
      { ...ok, verbs: { ...verbs, levels: ['N4', 'N4'] } },
      { ...ok, verbs: { ...verbs, forms: ['future'] } },
      { ...ok, verbs: { ...verbs, forms: [] } },
      { ...ok, verbs: { ...verbs, forms: ['adj_te'] } },
      { ...ok, verbs: { ...verbs, enabled: 'yes' } },
      { ...ok, verbs: { ...verbs, enabled: false } },
      { ...ok, adjectives: { ...adjectives, forms: ['te'] } },
      { ...ok, adjectives: { ...adjOn, levels: [] } },
      { ...ok, adjectives: undefined },
      // Milestone 9 shape.
      { levels: ['N4'], forms: ['te'], adjectiveLevels: ['N5'], adjectiveForms: [], count: 5, feedback: 'end' },
      { ...ok, count: 0 },
      { ...ok, count: 51 },
      { ...ok, feedback: 'later' },
      null,
    ]) {
      expect(isConjugationSetup(bad)).toBe(false);
    }
  });

  it('survives storage that throws', () => {
    const broken = {
      getItem: () => {
        throw new Error('denied');
      },
      setItem: () => {
        throw new Error('denied');
      },
      removeItem: () => {
        throw new Error('denied');
      },
    };
    const store = new LocalSettingsStore(broken);
    expect(store.load()).toEqual(DEFAULT_SETTINGS);
    expect(store.stored()).toBeNull();
    expect(() => store.save(DEFAULT_SETTINGS)).not.toThrow();
    expect(() => store.clear()).not.toThrow();
  });
});

describe('RestRepository.detectBackend', () => {
  it('uses feature detection on api/health', async () => {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse({ status: 'ok' })));
    const repo = createRepository(fetchFn);
    await expect(repo.detectBackend()).resolves.toBe(true);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/health');
    const down = createRepository(() => Promise.reject(new TypeError('offline')));
    await expect(down.detectBackend()).resolves.toBe(false);
  });
});

const library = {
  sets: [
    {
      id: 'week3.yaml',
      title: 'Week 3',
      level: 'N4',
      defaultLanguage: 'de',
      questionCount: 3,
      groupCount: 1,
      sections: { grammar: 2, listening: 1 },
    },
  ],
  problems: [{ file: 'broken.yaml', line: 4, message: 'unknown field "anwser" in question' }],
  loadedAt: '2026-11-10T06:00:00Z',
};

describe('RestRepository sets', () => {
  it('lists sets with problems', async () => {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse(library)));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.listSets()).resolves.toEqual(library);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/sets');
    expect(fetchFn.mock.calls[0]?.[1]?.method).toBe('GET');
  });

  it('reloads with POST', async () => {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse(library)));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.reload()).resolves.toEqual(library);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/reload');
    expect(fetchFn.mock.calls[0]?.[1]?.method).toBe('POST');
  });

  it('rejects malformed libraries', async () => {
    for (const bad of [
      {},
      { ...library, sets: [{ id: 1 }] },
      { ...library, problems: [{ file: 'x', line: '4', message: 'm' }] },
      { ...library, loadedAt: undefined },
    ]) {
      const repo = new RestRepository(() => Promise.resolve(jsonResponse(bad)), new LocalSettingsStore(null));
      await expect(repo.listSets()).rejects.toBeInstanceOf(RepositoryError);
    }
  });

  it('gets one set with an encoded id', async () => {
    const set = { id: 'week 3.yaml', questions: [], groups: [] };
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse(set)));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.getSet('week 3.yaml')).resolves.toEqual(set);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/sets/week%203.yaml');
  });

  it('reports a missing set with status 404', async () => {
    const repo = new RestRepository(
      () => Promise.resolve(jsonResponse({ error: 'set not found' }, 404)),
      new LocalSettingsStore(null),
    );
    await expect(repo.getSet('nope.yaml')).rejects.toMatchObject({ status: 404 });
  });

  it('builds relative, encoded media URLs', () => {
    const repo = new RestRepository(vi.fn<FetchFn>(), new LocalSettingsStore(null));
    expect(repo.mediaUrl('a.mp3')).toBe('api/media/a.mp3');
    expect(repo.mediaUrl('../x.png')).toBe('api/media/..%2Fx.png');
  });
});

describe('RestRepository events', () => {
  const event = {
    v: 1,
    ts: '2026-11-10T09:12:03Z',
    session: 'sess0001',
    mode: 'sprint',
    feedback: 'end',
    question: 'q-0001',
    group: null,
    set: 'a.yaml',
    section: 'grammar',
    format: 'choice',
    result: 'correct',
    ms: 1200,
    chosen: [1],
    order: [2, 1, 3],
  } as const;

  const conjugation = {
    ...event,
    mode: 'conjugation',
    feedback: 'immediate',
    question: 'verb-0001',
    set: 'n5-verbs.yaml',
    section: 'conjugation',
    format: 'typed',
    chosen: null,
    order: null,
    form: 'te',
    typed: 'たべて',
  } as const;

  it('lists events and problems, conjugation events apart', async () => {
    const problems = [{ file: 'progress/events.jsonl', line: 2, message: 'invalid JSON' }];
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse({ events: [event, conjugation], problems })));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.listEvents()).resolves.toEqual({ events: [event], conjugation: [conjugation], problems });
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/events');
  });

  it('lists verbs', async () => {
    const verbs = {
      lists: [{ id: 'n5.yaml', schema: 1, title: 'N5', level: 'N5', defaultLanguage: 'en', verbs: [] }],
      problems: [{ file: 'verbs/x.yaml', line: 0, message: 'file is empty' }],
    };
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse(verbs)));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.listVerbs()).resolves.toEqual(verbs);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/verbs');
    const bad = new RestRepository(() => Promise.resolve(jsonResponse({ lists: [{}], problems: [] })), new LocalSettingsStore(null));
    await expect(bad.listVerbs()).rejects.toBeInstanceOf(RepositoryError);
  });

  it('lists adjectives', async () => {
    const adjectives = {
      lists: [{ id: 'n5.yaml', schema: 1, title: 'N5', level: 'N5', defaultLanguage: 'en', adjectives: [] }],
      problems: [],
    };
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse(adjectives)));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await expect(repo.listAdjectives()).resolves.toEqual(adjectives);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/adjectives');
    const verbs = { lists: [{ id: 'n5.yaml', verbs: [] }], problems: [] };
    const bad = new RestRepository(() => Promise.resolve(jsonResponse(verbs)), new LocalSettingsStore(null));
    await expect(bad.listAdjectives()).rejects.toBeInstanceOf(RepositoryError);
  });

  it('rejects a malformed event log', async () => {
    const repo = new RestRepository(
      () => Promise.resolve(jsonResponse({ events: [], problems: [{ line: 1 }] })),
      new LocalSettingsStore(null),
    );
    await expect(repo.listEvents()).rejects.toBeInstanceOf(RepositoryError);
  });

  it('posts a batch as JSON', async () => {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(jsonResponse({ written: 1 })));
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(null));
    await repo.appendEvents([{ ...event, chosen: [1], order: [2, 1, 3] }]);
    const [url, init] = fetchFn.mock.calls[0] ?? [];
    expect(url).toBe('api/events');
    expect(init?.method).toBe('POST');
    expect((init?.headers as Record<string, string>)['Content-Type']).toBe('application/json');
    expect(JSON.parse(String(init?.body))).toEqual({ events: [event] });
  });

  it('throws when the server rejects the batch', async () => {
    const repo = new RestRepository(
      () => Promise.resolve(jsonResponse({ error: 'bad' }, 400)),
      new LocalSettingsStore(null),
    );
    await expect(repo.appendEvents([{ ...event, chosen: [1], order: [2, 1, 3] }])).rejects.toMatchObject({ status: 400 });
  });
});

describe('RestRepository admin', () => {
  const rawSet = {
    id: 'week 3.yaml',
    revision: 'r1',
    editable: true,
    header: { schema: 1, title: 'Week 3', level: 'N4', default_language: 'en' },
    questions: [{ id: 'q1', line: 7, data: { id: 'q1', prompt: 'x' }, editable: true, problems: [] }],
    groups: [],
    problems: [],
  };

  function repoWith(...responses: Response[]) {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(responses.shift() ?? jsonResponse({}, 500)));
    return { repo: new RestRepository(fetchFn, new LocalSettingsStore(null)), fetchFn };
  }

  it('gets a raw set by encoded name', async () => {
    const { repo, fetchFn } = repoWith(jsonResponse(rawSet));
    await expect(repo.getRawSet('week 3.yaml')).resolves.toEqual(rawSet);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/admin/sets/week%203.yaml');
  });

  it('rejects a malformed raw set', async () => {
    const { repo } = repoWith(jsonResponse({ ...rawSet, questions: [{ id: 1 }] }));
    await expect(repo.getRawSet('x.yaml')).rejects.toBeInstanceOf(RepositoryError);
  });

  it('sends the revision as If-Match and the data as JSON', async () => {
    const { repo, fetchFn } = repoWith(jsonResponse({ set: rawSet }));
    await repo.updateItem('week 3.yaml', 'r1', 'q1', { prompt: 'y', explanation: { de: 'D', en: 'E' } });
    const [url, init] = fetchFn.mock.calls[0] ?? [];
    const headers = init?.headers as Record<string, string>;
    expect(url).toBe('api/admin/sets/week%203.yaml/items/q1');
    expect(init?.method).toBe('PUT');
    expect(headers['If-Match']).toBe('"r1"');
    expect(String(init?.body)).toBe('{"prompt":"y","explanation":{"de":"D","en":"E"}}');
  });

  it('adds questions to the set or a group and returns the new id', async () => {
    const { repo, fetchFn } = repoWith(jsonResponse({ set: rawSet, id: 'new1' }, 201), jsonResponse({ set: rawSet, id: 'new2' }, 201));
    await expect(repo.addQuestion('a.yaml', 'r1', { prompt: 'x' })).resolves.toMatchObject({ id: 'new1' });
    await expect(repo.addQuestion('a.yaml', 'r1', { prompt: 'x' }, 'g 1')).resolves.toMatchObject({ id: 'new2' });
    expect(fetchFn.mock.calls.map((c) => c[0])).toEqual(['api/admin/sets/a.yaml/questions', 'api/admin/sets/a.yaml/groups/g%201/questions']);
  });

  it('creates and deletes sets', async () => {
    const { repo, fetchFn } = repoWith(jsonResponse({ set: rawSet }, 201), jsonResponse({ backup: '20261117-deleted-a.yaml' }));
    const header = { title: 'A', level: 'N4', default_language: 'en' };
    await repo.createSet('a.yaml', header);
    expect(JSON.parse(String(fetchFn.mock.calls[0]?.[1]?.body))).toEqual({ name: 'a.yaml', header });
    await expect(repo.deleteSet('a.yaml', 'r1')).resolves.toBe('20261117-deleted-a.yaml');
    expect(fetchFn.mock.calls[1]?.[1]?.method).toBe('DELETE');
  });

  it('turns admin errors into details', async () => {
    const problems = [{ file: 'a.yaml', line: 9, message: 'answer 5 is out of range' }];
    const { repo } = repoWith(jsonResponse({ error: 'the change has problems', code: 'invalid', problems }, 422));
    await expect(repo.updateItem('a.yaml', 'r1', 'q1', {})).rejects.toMatchObject({
      status: 422,
      details: { code: 'invalid', problems, serverMessage: 'the change has problems' },
    });
  });

  it('uploads media as multipart with the file last', async () => {
    const { repo, fetchFn } = repoWith(jsonResponse({ error: 'exists', code: 'media-exists', suggestion: 'park-2.png' }, 409), jsonResponse({ name: 'park-2.png', reused: false }));
    const file = new Blob(['png']);
    await expect(repo.uploadMedia(file, 'park.png')).rejects.toMatchObject({ details: { code: 'media-exists', suggestion: 'park-2.png' } });
    await expect(repo.uploadMedia(file, 'park.png', 'rename')).resolves.toEqual({ name: 'park-2.png', reused: false });
    const init = fetchFn.mock.calls[1]?.[1];
    const form = init?.body as FormData;
    expect([...form.keys()]).toEqual(['name', 'onConflict', 'file']);
    expect(form.get('onConflict')).toBe('rename');
    expect((init?.headers as Record<string, string>)['Content-Type']).toBeUndefined();
  });

  it('lists and deletes media', async () => {
    const list = { files: [{ name: 'a.png', kind: 'image', size: 3, usedBy: [] }], unscanned: [] };
    const { repo, fetchFn } = repoWith(jsonResponse(list), jsonResponse({ deleted: 'a b.png' }));
    await expect(repo.listMedia()).resolves.toEqual(list);
    await repo.deleteMedia('a b.png');
    expect(fetchFn.mock.calls[1]?.[0]).toBe('api/admin/media/a%20b.png');
  });
});

describe('RestRepository export and import', () => {
  function repoWith(...responses: Response[]) {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(responses.shift() ?? jsonResponse({}, 500)));
    return { repo: new RestRepository(fetchFn, new LocalSettingsStore(null)), fetchFn };
  }

  const preview = {
    token: 't1',
    expires: '2026-11-17T09:00:00Z',
    items: [{ id: 'q1', kind: 'question', questions: 1, file: 'a.yaml', line: 6, status: 'new', target: 'a.yaml' }],
    media: [],
    missingMedia: [],
    problems: [],
    blocked: [],
    counts: { new: 1, updated: 0, unchanged: 0, skipped: 0 },
  };

  it('exports chosen sets as a file', async () => {
    const { repo, fetchFn } = repoWith(new Response('PK zip', { status: 200 }), new Response('schema: 1\n', { status: 200 }));
    const zip = await repo.exportSets(['week 3.yaml']);
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/admin/export?set=week+3.yaml');
    expect(zip.name).toBe('week 3.zip');
    expect(await zip.data.text()).toBe('PK zip');
    const yaml = await repo.exportSets(['a.yaml'], 'yaml');
    expect(fetchFn.mock.calls[1]?.[0]).toBe('api/admin/export?set=a.yaml&format=yaml');
    expect(yaml.name).toBe('a.yaml');
  });

  it('names exports like the server', () => {
    const now = new Date(2026, 10, 7);
    expect(exportName(['a.yml'], 'zip', now)).toBe('a.zip');
    expect(exportName(['a.yaml', 'b.yaml'], 'zip', now)).toBe('jlpt-sets-20261107.zip');
    expect(exportName(['a.yaml'], 'yaml', now)).toBe('a.yaml');
  });

  it('reports export errors', async () => {
    const { repo } = repoWith(jsonResponse({ error: 'not found', code: 'not-found' }, 404));
    await expect(repo.exportSets(['x.yaml'])).rejects.toMatchObject({ status: 404, details: { code: 'not-found' } });
  });

  it('previews, applies, and discards an import', async () => {
    const result = { files: ['a.yaml'], media: [], counts: preview.counts };
    const { repo, fetchFn } = repoWith(jsonResponse(preview), jsonResponse(result), new Response(null, { status: 204 }));
    await expect(repo.previewImport(new Blob(['schema: 1']), 'a.yaml')).resolves.toEqual(preview);
    const [url, init] = fetchFn.mock.calls[0] ?? [];
    expect(url).toBe('api/admin/import');
    expect(init?.method).toBe('POST');
    expect((init?.body as FormData).get('file')).toBeInstanceOf(Blob);

    await expect(repo.applyImport('t1', { validOnly: true, media: { 'a.png': 'keep-both' } })).resolves.toEqual(result);
    const [applyUrl, applyInit] = fetchFn.mock.calls[1] ?? [];
    expect(applyUrl).toBe('api/admin/import/t1');
    expect(JSON.parse(String(applyInit?.body))).toEqual({ validOnly: true, media: { 'a.png': 'keep-both' } });

    await expect(repo.discardImport('t1')).resolves.toBeUndefined();
    expect(fetchFn.mock.calls[2]?.[1]?.method).toBe('DELETE');
  });

  it('rejects a malformed preview and passes on stale', async () => {
    const { repo } = repoWith(jsonResponse({ token: 't' }), jsonResponse({ error: 'changed', code: 'stale' }, 409));
    await expect(repo.previewImport(new Blob(['x']), 'a.yaml')).rejects.toBeInstanceOf(RepositoryError);
    await expect(repo.applyImport('t', { validOnly: false, media: {} })).rejects.toMatchObject({ details: { code: 'stale' } });
  });
});

describe('RestRepository progress', () => {
  function repoWith(...responses: Response[]) {
    const fetchFn = vi.fn<FetchFn>(() => Promise.resolve(responses.shift() ?? jsonResponse({}, 500)));
    return { repo: new RestRepository(fetchFn, new LocalSettingsStore(null)), fetchFn };
  }

  it('exports the events file', async () => {
    const { repo, fetchFn } = repoWith(new Response('{"v":1}\n', { status: 200 }));
    const file = await repo.exportProgress();
    expect(fetchFn.mock.calls[0]?.[0]).toBe('api/progress/export');
    expect(file.name).toBe(progressExportName(new Date()));
    expect(await file.data.text()).toBe('{"v":1}\n');
    expect(progressExportName(new Date(2026, 0, 5))).toBe('jlpt-progress-20260105.jsonl');
  });

  it('resets with confirmation and returns the backup name', async () => {
    const { repo, fetchFn } = repoWith(jsonResponse({ backup: '20261117-083000-events.jsonl' }), jsonResponse({ backup: '' }));
    await expect(repo.resetProgress()).resolves.toBe('20261117-083000-events.jsonl');
    const [url, init] = fetchFn.mock.calls[0] ?? [];
    expect(url).toBe('api/progress/reset');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(String(init?.body))).toEqual({ confirm: true });
    await expect(repo.resetProgress()).resolves.toBeNull();
  });
});
