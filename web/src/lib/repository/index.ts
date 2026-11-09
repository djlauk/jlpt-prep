import { detectBackend, RestRepository, type FetchFn } from './rest';
import { browserStorage, LocalSettingsStore } from './settings-store';
import type { Repository } from './types';

export { getRepository, setRepository } from './context';
export * from './types';

export interface RepositorySetup {
  repository: Repository;
  /** Feature detection result: is the local server running? */
  backendAvailable: boolean;
}

/**
 * Creates the repository for this environment. Static mode (no backend,
 * IndexedDB) arrives with the PWA milestone; until then the REST repository
 * is used and backendAvailable tells the UI whether it can reach the server.
 */
export async function createRepository(
  fetchFn: FetchFn = (input, init) => globalThis.fetch(input, init),
): Promise<RepositorySetup> {
  const backendAvailable = await detectBackend(fetchFn);
  return {
    repository: new RestRepository(fetchFn, new LocalSettingsStore(browserStorage())),
    backendAvailable,
  };
}
