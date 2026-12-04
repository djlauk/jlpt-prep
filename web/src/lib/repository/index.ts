import { LocalDraftStore } from './draft-store';
import { RestRepository, type FetchFn } from './rest';
import { browserStorage, LocalSettingsStore } from './settings-store';
import type { Repository } from './types';

export { getRepository, setRepository } from './context';
export * from './types';

/**
 * Creates the repository for this environment. Static mode (IndexedDB, no
 * backend) arrives with the PWA milestone; until then it is always REST.
 * Use repository.detectBackend() to learn whether the server is running.
 */
export function createRepository(
  fetchFn: FetchFn = (input, init) => globalThis.fetch(input, init),
): Repository {
  return new RestRepository(fetchFn, new LocalSettingsStore(browserStorage()), new LocalDraftStore(browserStorage()));
}
