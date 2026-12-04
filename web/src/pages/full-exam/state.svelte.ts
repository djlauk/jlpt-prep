import type { Repository } from '../../lib/repository';
import type { ExamRun } from '../../lib/session/exam.svelte';
import { SessionFlow, type EventStore } from '../../lib/session/flow.svelte';

type DraftStore = Pick<Repository, 'saveExamDraft' | 'clearExamDraft'>;

/**
 * The full exam across pages: the SessionFlow (setup, run, result) plus the
 * running ExamRun. The run is saved as a draft, so a reload can continue it.
 */
class FullExamState {
  readonly flow = new SessionFlow<{ examId: string }>();
  run = $state<ExamRun | null>(null);
  /** Set the moment the exam ends, so no late save brings the draft back. */
  #ended = false;

  start(run: ExamRun, store: DraftStore) {
    this.run = run;
    this.#ended = false;
    this.flow.start(run.session, { examId: run.exam.id });
    void this.save(store);
  }

  /** Saves the draft of the running exam. False if it could not be stored. */
  async save(store: DraftStore): Promise<boolean> {
    const draft = !this.#ended && this.flow.phase.kind === 'run' ? this.run?.draft() : null;
    return draft ? store.saveExamDraft(draft) : true;
  }

  /** Ends the exam, drops the draft, and writes the events. */
  async evaluate(store: EventStore & DraftStore) {
    if (this.#ended) return;
    this.#ended = true;
    await store.clearExamDraft();
    await this.flow.evaluate(store);
  }

  /** Throws the running exam away. */
  async discard(store: EventStore & DraftStore) {
    if (this.#ended) return;
    this.#ended = true;
    await store.clearExamDraft();
    await this.flow.discard(store);
    this.run = null;
  }

  restart() {
    this.run = null;
    this.flow.restart();
  }
}

export const fullExam = new FullExamState();
