/**
 * One conjugation drill session: items, typed answers, timing, events.
 * Pages call its methods and hold no answer logic.
 */

import type { ConjugationEvent, FeedbackMode, Result } from '../repository/types';
import { isoTime } from '../session/random';
import { checkAnswer } from './answer';
import type { Conjugation, Hint } from './conjugate';
import { romajiToKana } from './romaji';
import type { DrillItem } from './select';
import { conjugateWord } from './word';

export interface DrillEntry extends DrillItem {
  conjugation: Conjugation;
}

export interface DrillAnswer {
  /** null until answered; then correct, wrong, or unknown. */
  result: Exclude<Result, 'unanswered'> | null;
  /** The normalized input; null for unknown. */
  typed: string | null;
  hint: Hint['hint'] | null;
  /** Time on screen until the answer. */
  ms: number;
  /** Epoch ms of the answer. */
  at: number;
}

export interface DrillCounts {
  correct: number;
  wrong: number;
  unknown: number;
  unanswered: number;
}

export interface DrillOptions {
  id: string;
  feedback: FeedbackMode;
  items: readonly DrillItem[];
  /** Clock in epoch ms; injected for tests. */
  now?: () => number;
}

export class Drill {
  readonly id: string;
  readonly feedback: FeedbackMode;
  readonly entries: readonly DrillEntry[];
  /** Position of the shown item; entries.length once all are done. */
  index = $state(0);
  answers = $state<(DrillAnswer | null)[]>([]);
  /** Set when the session ended; open items count as unanswered. */
  finished = $state(false);
  /** Per item: the form's pattern was shown before answering. */
  hinted = $state<boolean[]>([]);

  readonly #now: () => number;
  #shownAt: number;
  #endedAt = 0;

  constructor(o: DrillOptions) {
    this.id = o.id;
    this.feedback = o.feedback;
    this.entries = o.items.map((it) => ({ ...it, conjugation: conjugateWord(it.word, it.form) }));
    this.answers = this.entries.map(() => null);
    this.hinted = this.entries.map(() => false);
    this.#now = o.now ?? Date.now;
    this.#shownAt = this.#now();
  }

  get current(): DrillEntry | null {
    return this.entries[this.index] ?? null;
  }

  get currentAnswer(): DrillAnswer | null {
    return this.answers[this.index] ?? null;
  }

  /** True if the shown item's pattern is visible before answering. */
  get currentHinted(): boolean {
    return this.hinted[this.index] ?? false;
  }

  /** Shows the pattern of the shown item; recorded in its event. Only before answering. */
  showHint() {
    if (!this.current || this.finished || this.currentAnswer) return;
    this.hinted[this.index] = true;
  }

  /** True once every item has an answer. */
  get complete(): boolean {
    return this.answers.every((a) => a !== null);
  }

  /**
   * Answers the shown item. Empty input means "I don't know". Romaji is
   * converted first. Does nothing if already answered or finished.
   */
  submit(input: string): DrillAnswer | null {
    const entry = this.current;
    if (!entry || this.finished || this.currentAnswer) return null;
    const at = this.#now();
    const ms = Math.max(0, at - this.#shownAt);
    const kana = romajiToKana(input, true);
    let answer: DrillAnswer;
    if (kana.trim() === '') {
      answer = { result: 'unknown', typed: null, hint: null, ms, at };
    } else {
      const checked = checkAnswer(entry.conjugation, kana);
      answer = { result: checked.correct ? 'correct' : 'wrong', typed: checked.normalized, hint: checked.hint, ms, at };
    }
    this.answers[this.index] = answer;
    if (this.feedback === 'end') this.next();
    return answer;
  }

  /** Moves to the next item. False at the end. */
  next(): boolean {
    if (this.index >= this.entries.length) return false;
    this.index++;
    this.#shownAt = this.#now();
    return this.index < this.entries.length;
  }

  /** Ends the session; open items become unanswered. */
  finish() {
    if (this.finished) return;
    this.finished = true;
    this.#endedAt = this.#now();
  }

  counts(): DrillCounts {
    const c: DrillCounts = { correct: 0, wrong: 0, unknown: 0, unanswered: 0 };
    for (const a of this.answers) c[a?.result ?? 'unanswered']++;
    return c;
  }

  /** One event per item; call after finish. */
  events(): ConjugationEvent[] {
    return this.entries.map((e, i) => {
      const a = this.answers[i] ?? null;
      const shown = i === this.index && !a ? Math.max(0, this.#endedAt - this.#shownAt) : 0;
      const ev: ConjugationEvent = {
        v: 1,
        ts: isoTime(a?.at ?? this.#endedAt),
        session: this.id,
        mode: 'conjugation',
        feedback: this.feedback,
        question: e.word.id,
        group: null,
        set: e.list,
        section: 'conjugation',
        format: 'typed',
        result: a?.result ?? 'unanswered',
        ms: a?.ms ?? shown,
        chosen: null,
        order: null,
        form: e.form,
      };
      if (a?.typed) ev.typed = a.typed;
      if (this.hinted[i]) ev.hint = true;
      return ev;
    });
  }
}
