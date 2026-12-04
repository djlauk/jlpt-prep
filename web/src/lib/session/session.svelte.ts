import {
  EVENT_SCHEMA_VERSION,
  type AnswerEvent,
  type FeedbackMode,
  type Group,
  type OrderingQuestion,
  type Question,
  type QuestionSet,
  type Result,
  type Section,
  type SessionMode,
} from '../repository';
import { identity, isoTime, shuffle, type Rng } from './random';
import type { Unit } from './select';

/** Indices are 1-based into the question's original options or tokens. */
export type Answer =
  | { kind: 'choice'; option: number }
  | { kind: 'ordering'; tokens: number[] }
  | { kind: 'unknown' };

export interface SessionItem {
  question: Question;
  group: Group | null;
  set: Pick<QuestionSet, 'id' | 'defaultLanguage'>;
  /** Display order: 1-based indices into the original options or tokens. */
  order: number[];
  answer: Answer | null;
  /** Ordering in progress: picked token indices. */
  draft: number[];
  /** Immediate feedback: confirmed, no more changes. */
  locked: boolean;
  /** Time on screen in ms, summed over visits. */
  ms: number;
  /** ms when the answer was last set. */
  msAtAnswer: number;
  /** Epoch ms of the last answer change. */
  answeredAt: number | null;
}

export type Counts = Record<Result, number>;

/** Items to work on: [from, to). Empty when from === to. */
export interface ItemWindow {
  from: number;
  to: number;
}

/** What it takes to continue a session later (plain JSON). */
export interface SessionSnapshot {
  id: string;
  mode: SessionMode;
  feedback: FeedbackMode;
  audioPlays: number | null;
  items: SessionItem[];
  plays: Record<string, number>;
  index: number;
  window: ItemWindow | null;
}

export interface SessionOptions {
  id: string;
  mode: SessionMode;
  feedback: FeedbackMode;
  units: readonly Unit[];
  rng: Rng;
  /** Plays per audio file while the session runs. Missing or null: unlimited. */
  audioPlays?: number | null;
  /** Epoch ms. Injected for tests. */
  now?: () => number;
}

/** Tries this often to shuffle ordering tokens into a wrong order. */
const SHUFFLE_TRIES = 50;

/** Display order for a question. Listening and shuffle: false keep the file order. */
export function displayOrder(q: Question, rng: Rng): number[] {
  if (q.format === 'choice') {
    const base = identity(q.options.length);
    return q.shuffle ? shuffle(base, rng) : base;
  }
  const correct = correctOrders(q).map((o) => o.join(','));
  let order = identity(q.tokens.length);
  for (let i = 0; i < SHUFFLE_TRIES && correct.includes(order.join(',')); i++) {
    order = shuffle(order, rng);
  }
  return order;
}

/** All correct token orders as 1-based indices into tokens. */
export function correctOrders(q: OrderingQuestion): number[][] {
  const main = identity(q.tokens.length);
  const alts = (q.alternatives ?? []).map((alt) => alt.map((t) => q.tokens.indexOf(t) + 1));
  return [main, ...alts];
}

export function isCorrect(q: Question, a: Answer): boolean {
  if (a.kind === 'unknown') return false;
  if (a.kind === 'choice') return q.format === 'choice' && q.answer === a.option;
  if (q.format !== 'ordering') return false;
  const got = a.tokens.join(',');
  return correctOrders(q).some((o) => o.join(',') === got);
}

/**
 * One drill session: items, answers, navigation, timing, and the events it
 * produces. Pure logic; pages render it and map keys to these methods.
 */
export class Session {
  readonly id: string;
  readonly mode: SessionMode;
  readonly feedback: FeedbackMode;
  readonly audioPlays: number | null;
  items = $state<SessionItem[]>([]);
  /** Plays started per audio owner (group or question ID). */
  plays = $state<Record<string, number>>({});
  index = $state(0);
  finished = $state(false);
  /** Only these items can be visited and answered. null: all. */
  window = $state<ItemWindow | null>(null);

  readonly #now: () => number;
  #shownAt: number;
  #suspended = false;

  constructor(opts: SessionOptions) {
    this.id = opts.id;
    this.mode = opts.mode;
    this.feedback = opts.feedback;
    this.audioPlays = opts.audioPlays ?? null;
    this.#now = opts.now ?? (() => Date.now());
    this.#shownAt = this.#now();
    this.items = opts.units.flatMap((u) =>
      u.questions.map((question) => ({
        question,
        group: u.group,
        set: { id: u.set.id, defaultLanguage: u.set.defaultLanguage },
        order: displayOrder(question, opts.rng),
        answer: null,
        draft: [],
        locked: false,
        ms: 0,
        msAtAnswer: 0,
        answeredAt: null,
      })),
    );
  }

  /** Continues a session from snapshot(). */
  static restore(snap: SessionSnapshot, now?: () => number): Session {
    const s = new Session({
      id: snap.id,
      mode: snap.mode,
      feedback: snap.feedback,
      units: [],
      rng: Math.random,
      audioPlays: snap.audioPlays,
      ...(now ? { now } : {}),
    });
    s.items = snap.items;
    s.plays = snap.plays;
    s.index = snap.index;
    s.window = snap.window;
    return s;
  }

  snapshot(): SessionSnapshot {
    this.#flush();
    return $state.snapshot({
      id: this.id,
      mode: this.mode,
      feedback: this.feedback,
      audioPlays: this.audioPlays,
      items: this.items,
      plays: this.plays,
      index: this.index,
      window: this.window,
    });
  }

  get current(): SessionItem | undefined {
    return this.items[this.index];
  }

  /** Inside the window: may be visited. */
  inWindow(index: number): boolean {
    return this.window === null || (index >= this.window.from && index < this.window.to);
  }

  /** Limits work to [from, to). Moves to from if the current item is outside. */
  setWindow(window: ItemWindow | null) {
    this.#flush();
    this.window = window;
    if (window && !this.inWindow(this.index) && window.from < window.to) this.index = window.from;
  }

  /** The answer counts: confirmed (immediate feedback) or given (feedback at end). */
  committed(item: SessionItem): boolean {
    return this.feedback === 'immediate' ? item.locked : item.answer !== null;
  }

  editable(item: SessionItem): boolean {
    return !this.finished && !item.locked && this.inWindow(this.items.indexOf(item));
  }

  /** Correct answer, explanation, and transcript may be shown. */
  revealed(item: SessionItem): boolean {
    return this.finished || item.locked;
  }

  result(item: SessionItem): Result {
    if (!this.committed(item) || !item.answer) return 'unanswered';
    if (item.answer.kind === 'unknown') return 'unknown';
    return isCorrect(item.question, item.answer) ? 'correct' : 'wrong';
  }

  get openCount(): number {
    return this.items.filter((it) => !this.committed(it)).length;
  }

  counts(): Counts {
    const c: Counts = { correct: 0, wrong: 0, unknown: 0, unanswered: 0 };
    for (const it of this.items) c[this.result(it)]++;
    return c;
  }

  /**
   * Plays left for the audio of a group or question (its ID). null:
   * unlimited, also once the session is finished (review).
   */
  playsLeft(owner: string): number | null {
    if (this.audioPlays === null || this.finished) return null;
    return Math.max(0, this.audioPlays - (this.plays[owner] ?? 0));
  }

  /** Records a play that starts from the beginning. False if none is left. */
  startPlay(owner: string): boolean {
    const left = this.playsLeft(owner);
    if (left === null) return true;
    if (left === 0) return false;
    this.plays[owner] = (this.plays[owner] ?? 0) + 1;
    return true;
  }

  /** Counts per section, in the order sections first appear. */
  countsBySection(): { section: Section; counts: Counts }[] {
    const out: { section: Section; counts: Counts }[] = [];
    for (const it of this.items) {
      const section = it.question.section;
      let entry = out.find((e) => e.section === section);
      if (!entry) {
        entry = { section, counts: { correct: 0, wrong: 0, unknown: 0, unanswered: 0 } };
        out.push(entry);
      }
      entry.counts[this.result(it)]++;
    }
    return out;
  }

  /** Choice: pick the option at display position pos (1-based). */
  choose(pos: number): boolean {
    const it = this.current;
    if (!it || !this.editable(it) || it.question.format !== 'choice') return false;
    const option = it.order[pos - 1];
    if (option === undefined) return false;
    this.#setAnswer(it, { kind: 'choice', option });
    return true;
  }

  /** Ordering: append the token at display position pos (1-based). */
  pickToken(pos: number): boolean {
    const it = this.current;
    if (!it || !this.editable(it) || it.question.format !== 'ordering') return false;
    const token = it.order[pos - 1];
    if (token === undefined || it.draft.includes(token)) return false;
    if (it.answer?.kind === 'unknown') it.answer = null;
    it.draft.push(token);
    if (it.draft.length === it.order.length) {
      this.#setAnswer(it, { kind: 'ordering', tokens: [...it.draft] });
    }
    return true;
  }

  /** Ordering: remove the last picked token. */
  undoToken(): boolean {
    const it = this.current;
    if (!it || !this.editable(it) || it.draft.length === 0) return false;
    it.draft.pop();
    if (it.answer) this.#setAnswer(it, null);
    return true;
  }

  /** "I don't know". Locks at once with immediate feedback. */
  unknown(): boolean {
    const it = this.current;
    if (!it || !this.editable(it)) return false;
    it.draft = [];
    this.#setAnswer(it, { kind: 'unknown' });
    if (this.feedback === 'immediate') it.locked = true;
    return true;
  }

  /** Immediate feedback: lock the current answer. False if nothing to confirm. */
  confirm(): boolean {
    const it = this.current;
    if (this.feedback !== 'immediate' || !it || it.locked || !it.answer || this.finished) return false;
    it.locked = true;
    return true;
  }

  goTo(index: number): boolean {
    if (index < 0 || index >= this.items.length || index === this.index) return false;
    if (!this.finished && !this.inWindow(index)) return false;
    this.#flush();
    this.index = index;
    return true;
  }

  next(): boolean {
    return this.goTo(this.index + 1);
  }

  prev(): boolean {
    return this.goTo(this.index - 1);
  }

  /** Stops the clock while the session is not on screen (page left). */
  suspend() {
    this.#flush();
    this.#suspended = true;
  }

  resume() {
    this.#shownAt = this.#now();
    this.#suspended = false;
  }

  /** Ends the session. Answers are frozen; returns the events to write. */
  finish(): AnswerEvent[] {
    if (!this.finished) {
      this.#flush();
      this.finished = true;
    }
    return this.events();
  }

  /** One event per item. Uncommitted items become unanswered. */
  events(): AnswerEvent[] {
    const end = this.#now();
    return this.items.map((it) => {
      const result = this.result(it);
      const answered = result === 'correct' || result === 'wrong';
      let chosen: number[] | null = null;
      if (answered && it.answer?.kind === 'choice') chosen = [it.answer.option];
      if (answered && it.answer?.kind === 'ordering') chosen = [...it.answer.tokens];
      const counted = result !== 'unanswered';
      return {
        v: EVENT_SCHEMA_VERSION,
        ts: isoTime(counted && it.answeredAt !== null ? it.answeredAt : end),
        session: this.id,
        mode: this.mode,
        feedback: this.feedback,
        question: it.question.id,
        group: it.group?.id ?? null,
        set: it.set.id,
        section: it.question.section,
        format: it.question.format,
        result,
        ms: Math.round(counted ? it.msAtAnswer : it.ms),
        chosen,
        order: [...it.order],
      };
    });
  }

  /**
   * Ends the session and writes its events. "discard" (abort only) writes
   * nothing. Throws if the events could not be saved; the session stays
   * finished so the caller can retry with appendEvents(session.events()).
   */
  async conclude(how: 'evaluate' | 'discard', store: { appendEvents(e: AnswerEvent[]): Promise<void> }): Promise<void> {
    const events = this.finish();
    if (how === 'evaluate' && events.length > 0) await store.appendEvents(events);
  }

  #setAnswer(it: SessionItem, answer: Answer | null) {
    this.#flush();
    it.answer = answer;
    it.msAtAnswer = it.ms;
    it.answeredAt = this.#now();
  }

  /** Adds the time since the last flush to the current item. */
  #flush() {
    const now = this.#now();
    const it = this.current;
    if (it && !this.finished && !this.#suspended) it.ms += Math.max(0, now - this.#shownAt);
    this.#shownAt = now;
  }
}
