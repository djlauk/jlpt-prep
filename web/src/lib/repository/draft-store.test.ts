import { describe, expect, it } from 'vitest';
import { EXAM_DRAFT_STORAGE_KEY, LocalDraftStore } from './draft-store';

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

describe('LocalDraftStore', () => {
  it('saves, loads, and clears one draft', () => {
    const store = new LocalDraftStore(new MemoryStorage());
    expect(store.load()).toBeNull();
    expect(store.save({ a: 1 })).toBe(true);
    expect(store.load()).toEqual({ a: 1 });
    store.clear();
    expect(store.load()).toBeNull();
  });

  it('survives broken data and failing storage', () => {
    const storage = new MemoryStorage();
    storage.setItem(EXAM_DRAFT_STORAGE_KEY, '{broken');
    expect(new LocalDraftStore(storage).load()).toBeNull();

    const full = new MemoryStorage();
    full.setItem = () => {
      throw new Error('quota');
    };
    expect(new LocalDraftStore(full).save({ a: 1 })).toBe(false);
    expect(new LocalDraftStore(null).save({ a: 1 })).toBe(false);
  });
});
