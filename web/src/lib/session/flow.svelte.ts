import type { AnswerEvent } from '../repository';
import type { Session } from './session.svelte';

export type SaveState = { kind: 'saving' } | { kind: 'saved' } | { kind: 'failed'; message: string };

export type Phase =
  | { kind: 'setup' }
  | { kind: 'run'; session: Session }
  | { kind: 'result'; session: Session; save: SaveState };

export interface EventStore {
  appendEvents(events: AnswerEvent[]): Promise<void>;
}

/**
 * Phases of one session mode (setup, run, result). Lives at module level
 * per mode, so leaving the page and coming back resumes the session instead
 * of losing it silently. C is the mode's setup, preselected next time.
 */
export class SessionFlow<C> {
  phase = $state<Phase>({ kind: 'setup' });
  /** Last setup, preselected for the next session. */
  config = $state<C | null>(null);

  start(session: Session, config: C) {
    this.config = config;
    this.phase = { kind: 'run', session };
  }

  /** Ends the running session, writes its events, shows the result. */
  async evaluate(store: EventStore) {
    if (this.phase.kind !== 'run') return;
    const session = this.phase.session;
    this.phase = { kind: 'result', session, save: { kind: 'saving' } };
    await this.#save(session, () => session.conclude('evaluate', store));
  }

  /** Writes the events again after a failed save. */
  async retrySave(store: EventStore) {
    if (this.phase.kind !== 'result' || this.phase.save.kind !== 'failed') return;
    const session = this.phase.session;
    this.phase = { ...this.phase, save: { kind: 'saving' } };
    await this.#save(session, () => store.appendEvents(session.events()));
  }

  /** Ends the running session without writing anything. */
  async discard(store: EventStore) {
    if (this.phase.kind !== 'run') return;
    await this.phase.session.conclude('discard', store);
    this.phase = { kind: 'setup' };
  }

  /** Back to setup for a new session. */
  restart() {
    this.phase = { kind: 'setup' };
  }

  async #save(session: Session, write: () => Promise<void>) {
    let save: SaveState;
    try {
      await write();
      save = { kind: 'saved' };
    } catch (err) {
      save = { kind: 'failed', message: err instanceof Error ? err.message : String(err) };
    }
    if (this.phase.kind === 'result' && this.phase.session === session) this.phase = { ...this.phase, save };
  }
}
