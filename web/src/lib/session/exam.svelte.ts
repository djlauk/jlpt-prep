// A full exam in progress: timed parts over one Session, pauses between
// parts, and a draft to continue after a reload (SPEC section 10).
import type { Exam } from '../repository';
import type { PartDraw } from './fullexam';
import type { Unit } from './select';
import { Session, type SessionSnapshot } from './session.svelte';

export type ExamPhase = 'part' | 'pause' | 'done';

/** How the last part ended. */
export type PartEnd = 'time' | 'user';

const DRAFT_VERSION = 1;
const MINUTE = 60_000;

/** Saved state of a running exam (plain JSON, kept in browser storage). */
export interface ExamDraft {
  v: typeof DRAFT_VERSION;
  exam: Exam;
  /** First item of each part, plus the item count at the end. */
  bounds: number[];
  part: number;
  phase: 'part' | 'pause';
  /** Epoch ms; wall clock, so time runs on while the app is closed. */
  deadline: number | null;
  lastEnd: PartEnd | null;
  session: SessionSnapshot;
}

export interface ExamRunOptions {
  exam: Exam;
  session: Session;
  /** Items per part, in session order. */
  partSizes: number[];
  now?: () => number;
}

interface RunState {
  bounds: number[];
  part: number;
  phase: ExamPhase;
  deadline: number | null;
  lastEnd: PartEnd | null;
}

/** Time left before the warning: 5 minutes, like the announcement in the real test. */
export const WARN_MS = 5 * MINUTE;

/** Remaining time as m:ss or h:mm:ss, rounded up to whole seconds. */
export function formatClock(ms: number): string {
  const total = Math.max(0, Math.ceil(ms / 1000));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = String(total % 60).padStart(2, '0');
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
}

/** All drawn units in exam order: the units for the Session. */
export function examUnits(draws: readonly PartDraw[]): Unit[] {
  return draws.flatMap((d) => d.sections.flatMap((s) => s.units));
}

/** Items per part of an assembled exam, matching examUnits. */
export function partSizes(draws: readonly PartDraw[]): number[] {
  return draws.map((d) => d.sections.reduce((n, s) => n + s.units.reduce((m, u) => m + u.questions.length, 0), 0));
}

export class ExamRun {
  readonly exam: Exam;
  readonly session: Session;
  readonly bounds: readonly number[];
  part = $state(0);
  phase = $state<ExamPhase>('part');
  deadline = $state<number | null>(null);
  lastEnd = $state<PartEnd | null>(null);
  readonly #now: () => number;

  private constructor(exam: Exam, session: Session, state: RunState, now: () => number) {
    this.exam = exam;
    this.session = session;
    this.bounds = state.bounds;
    this.part = state.part;
    this.phase = state.phase;
    this.deadline = state.deadline;
    this.lastEnd = state.lastEnd;
    this.#now = now;
  }

  /** Starts the first part. */
  static start(opts: ExamRunOptions): ExamRun {
    const bounds = [0];
    for (const n of opts.partSizes) bounds.push((bounds.at(-1) ?? 0) + n);
    const state: RunState = { bounds, part: 0, phase: 'part', deadline: null, lastEnd: null };
    const run = new ExamRun(opts.exam, opts.session, state, opts.now ?? (() => Date.now()));
    run.#start(0);
    return run;
  }

  /**
   * Continues from a draft, or null if it is unusable. Time ran on: a part
   * whose deadline passed meanwhile has ended.
   */
  static restore(draft: unknown, now: () => number = () => Date.now()): ExamRun | null {
    if (!isDraft(draft)) return null;
    const run = new ExamRun(draft.exam, Session.restore(draft.session, now), { ...draft, bounds: [...draft.bounds] }, now);
    if (run.phase === 'pause') run.session.suspend();
    run.tick();
    return run;
  }

  get parts(): number {
    return this.bounds.length - 1;
  }

  get isLastPart(): boolean {
    return this.part >= this.parts - 1;
  }

  /** Milliseconds left in the running part; 0 when not running. */
  remaining(): number {
    if (this.phase !== 'part' || this.deadline === null) return 0;
    return Math.max(0, this.deadline - this.#now());
  }

  /** Items of a part: [from, to). */
  range(part: number): { from: number; to: number } {
    return { from: this.bounds[part] ?? 0, to: this.bounds[part + 1] ?? 0 };
  }

  /** Ends the running part when its time is up. True if it did. */
  tick(): boolean {
    if (this.phase !== 'part' || this.deadline === null || this.#now() < this.deadline) return false;
    this.endPart('time');
    return true;
  }

  /** Ends the running part: a pause follows, or after the last part, the end. */
  endPart(how: PartEnd) {
    if (this.phase !== 'part') return;
    this.lastEnd = how;
    this.deadline = null;
    const end = this.bounds[this.part + 1] ?? 0;
    this.session.setWindow({ from: end, to: end });
    if (this.isLastPart) {
      this.phase = 'done';
    } else {
      this.phase = 'pause';
      this.session.suspend();
    }
  }

  /** After a pause: starts the next part. */
  continue(): boolean {
    if (this.phase !== 'pause') return false;
    this.#start(this.part + 1);
    return true;
  }

  #start(part: number) {
    this.part = part;
    this.phase = 'part';
    this.deadline = this.#now() + (this.exam.parts[part]?.minutes ?? 0) * MINUTE;
    this.session.setWindow(this.range(part));
    this.session.resume();
  }

  /** The draft to save; null once the exam is done. */
  draft(): ExamDraft | null {
    if (this.phase === 'done') return null;
    return {
      v: DRAFT_VERSION,
      exam: $state.snapshot(this.exam) as Exam,
      bounds: [...this.bounds],
      part: this.part,
      phase: this.phase,
      deadline: this.deadline,
      lastEnd: this.lastEnd,
      session: this.session.snapshot(),
    };
  }
}

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

/** Shape check of our own data from browser storage (another version may have written it). */
function isDraft(v: unknown): v is ExamDraft {
  if (!isObject(v) || v['v'] !== DRAFT_VERSION) return false;
  const exam = v['exam'];
  const session = v['session'];
  const bounds = v['bounds'];
  const part = v['part'];
  if (!isObject(exam) || !Array.isArray(exam['parts']) || !isObject(exam['scoring'])) return false;
  if (!isObject(session) || !Array.isArray(session['items']) || typeof session['id'] !== 'string') return false;
  if (!Array.isArray(bounds) || bounds.length !== exam['parts'].length + 1 || !bounds.every((b) => Number.isInteger(b))) return false;
  if (bounds.at(-1) !== session['items'].length) return false;
  if (typeof part !== 'number' || !Number.isInteger(part) || part < 0 || part >= exam['parts'].length) return false;
  if (v['phase'] !== 'part' && v['phase'] !== 'pause') return false;
  return v['deadline'] === null || typeof v['deadline'] === 'number';
}
