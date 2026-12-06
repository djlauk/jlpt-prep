import type { Drill } from '../../lib/conjugation/drill.svelte';
import type { StoredEvent } from '../../lib/repository';
import type { SaveState } from '../../lib/session/flow.svelte';

export type { SaveState };

export type DrillPhase = { kind: 'setup' } | { kind: 'run'; drill: Drill } | { kind: 'result'; drill: Drill; save: SaveState };

export interface DrillEventStore {
  appendEvents(events: StoredEvent[]): Promise<void>;
}

/**
 * Phases of the conjugation drill. Module level, so leaving the page and
 * coming back resumes the drill.
 */
export class DrillFlow {
  phase = $state<DrillPhase>({ kind: 'setup' });

  start(drill: Drill) {
    this.phase = { kind: 'run', drill };
  }

  /** Ends the drill, writes its events, shows the result. */
  async evaluate(store: DrillEventStore) {
    if (this.phase.kind !== 'run') return;
    const drill = this.phase.drill;
    drill.finish();
    this.phase = { kind: 'result', drill, save: { kind: 'saving' } };
    await this.#save(drill, store);
  }

  async retrySave(store: DrillEventStore) {
    if (this.phase.kind !== 'result' || this.phase.save.kind !== 'failed') return;
    const drill = this.phase.drill;
    this.phase = { ...this.phase, save: { kind: 'saving' } };
    await this.#save(drill, store);
  }

  /** Ends the drill without writing anything. */
  discard() {
    if (this.phase.kind !== 'run') return;
    this.phase.drill.finish();
    this.phase = { kind: 'setup' };
  }

  restart() {
    this.phase = { kind: 'setup' };
  }

  async #save(drill: Drill, store: DrillEventStore) {
    let save: SaveState;
    try {
      await store.appendEvents(drill.events());
      save = { kind: 'saved' };
    } catch (err) {
      save = { kind: 'failed', message: err instanceof Error ? err.message : String(err) };
    }
    if (this.phase.kind === 'result' && this.phase.drill === drill) this.phase = { ...this.phase, save };
  }
}

export const drillFlow = new DrillFlow();
