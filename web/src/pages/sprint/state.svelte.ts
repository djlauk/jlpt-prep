import type { AnswerEvent, FeedbackMode, Section } from '../../lib/repository';
import type { Session } from '../../lib/session/session.svelte';

export interface SprintConfig {
  section: Section;
  /** null: all levels. */
  level: string | null;
  count: number;
  feedback: FeedbackMode;
}

export type SaveState = { kind: 'saving' } | { kind: 'saved' } | { kind: 'failed'; message: string };

export type Phase =
  | { kind: 'setup' }
  | { kind: 'run'; session: Session }
  | { kind: 'result'; session: Session; save: SaveState };

interface EventStore {
  appendEvents(events: AnswerEvent[]): Promise<void>;
}

/**
 * The sprint outlives the page component, so leaving #/sprint and coming
 * back resumes it instead of losing it silently.
 */
class SprintState {
  phase = $state<Phase>({ kind: 'setup' });
  /** Last setup, preselected for the next sprint. */
  config = $state<SprintConfig | null>(null);

  start(session: Session, config: SprintConfig) {
    this.config = config;
    this.phase = { kind: 'run', session };
  }

  /** Ends the running sprint, writes its events, shows the result. */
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

  /** Ends the running sprint without writing anything. */
  async discard(store: EventStore) {
    if (this.phase.kind !== 'run') return;
    await this.phase.session.conclude('discard', store);
    this.phase = { kind: 'setup' };
  }

  newSprint() {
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

export const sprint = new SprintState();
