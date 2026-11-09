import { describe, expect, it, vi } from 'vitest';
import { createRepository } from './index';
import { detectBackend, RestRepository, type FetchFn } from './rest';
import { DEFAULT_SETTINGS, LocalSettingsStore, SETTINGS_STORAGE_KEY } from './settings-store';
import { RepositoryError } from './types';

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

describe('settings (browser storage stand-in)', () => {
  it('returns defaults when nothing is stored', async () => {
    const repo = new RestRepository(vi.fn<FetchFn>(), new LocalSettingsStore(new MemoryStorage()));
    await expect(repo.getSettings()).resolves.toEqual(DEFAULT_SETTINGS);
  });

  it('round-trips saved settings (survives a reload)', async () => {
    const storage = new MemoryStorage();
    await new RestRepository(vi.fn<FetchFn>(), new LocalSettingsStore(storage)).saveSettings({
      language: 'de',
      theme: 'dark',
    });
    const reloaded = new RestRepository(vi.fn<FetchFn>(), new LocalSettingsStore(storage));
    await expect(reloaded.getSettings()).resolves.toEqual({ language: 'de', theme: 'dark' });
  });

  it('does not call the backend for settings yet', async () => {
    const fetchFn = vi.fn<FetchFn>();
    const repo = new RestRepository(fetchFn, new LocalSettingsStore(new MemoryStorage()));
    await repo.getSettings();
    await repo.saveSettings(DEFAULT_SETTINGS);
    expect(fetchFn).not.toHaveBeenCalled();
  });

  it('falls back to defaults per field for invalid data', () => {
    const storage = new MemoryStorage();
    storage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify({ language: 'jp', theme: 'dark' }));
    expect(new LocalSettingsStore(storage).load()).toEqual({ language: 'en', theme: 'dark' });
    storage.setItem(SETTINGS_STORAGE_KEY, '{not json');
    expect(new LocalSettingsStore(storage).load()).toEqual(DEFAULT_SETTINGS);
  });

  it('survives storage that throws', () => {
    const broken = {
      getItem: () => {
        throw new Error('denied');
      },
      setItem: () => {
        throw new Error('denied');
      },
    };
    const store = new LocalSettingsStore(broken);
    expect(store.load()).toEqual(DEFAULT_SETTINGS);
    expect(() => store.save(DEFAULT_SETTINGS)).not.toThrow();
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
