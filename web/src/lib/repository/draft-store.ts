// The running full exam, kept in browser storage so it can be continued
// after a reload or a closed tab. One draft at a time.

type KeyValueStorage = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>;

export const EXAM_DRAFT_STORAGE_KEY = 'jlpt.examDraft';

/** Storage errors (private mode, full or blocked storage) never break the app. */
export class LocalDraftStore {
  readonly #storage: KeyValueStorage | null;

  constructor(storage: KeyValueStorage | null) {
    this.#storage = storage;
  }

  /** The stored draft as parsed JSON, or null. */
  load(): unknown {
    try {
      const text = this.#storage?.getItem(EXAM_DRAFT_STORAGE_KEY);
      return text ? (JSON.parse(text) as unknown) : null;
    } catch {
      return null;
    }
  }

  /** False if it could not be stored. */
  save(draft: unknown): boolean {
    if (!this.#storage) return false;
    try {
      this.#storage.setItem(EXAM_DRAFT_STORAGE_KEY, JSON.stringify(draft));
      return true;
    } catch {
      return false;
    }
  }

  clear(): void {
    try {
      this.#storage?.removeItem(EXAM_DRAFT_STORAGE_KEY);
    } catch {
      // Nothing to do.
    }
  }
}
