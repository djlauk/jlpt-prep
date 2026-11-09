import { createContext } from 'svelte';
import type { Repository } from './types';

/** Components get the repository from context, never construct one. */
export const [getRepository, setRepository] = createContext<Repository>();
