import type { AnswerEvent, LoadProblem, Repository } from '../repository';
import { buildUnits, type Unit } from './select';

/** Everything a session setup needs: all units and the event log. */
export interface Pool {
  units: Unit[];
  events: AnswerEvent[];
  eventProblems: LoadProblem[];
  /** Number of load problems in the question sets. */
  setProblems: number;
}

/** Loads all sets and events. null: no backend. Throws on load errors. */
export async function loadPool(repository: Pick<Repository, 'detectBackend' | 'listSets' | 'getSet' | 'listEvents'>): Promise<Pool | null> {
  if (!(await repository.detectBackend())) return null;
  const [library, log] = await Promise.all([repository.listSets(), repository.listEvents()]);
  const sets = await Promise.all(library.sets.map((s) => repository.getSet(s.id)));
  return { units: buildUnits(sets), events: log.events, eventProblems: log.problems, setProblems: library.problems.length };
}
