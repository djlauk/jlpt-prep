// Display helpers for progress values.
import { i18n } from '../i18n/i18n.svelte';
import type { Question } from '../repository';
import { rate, type Tally } from './stats';

/** "84 %" or null below the minimum. */
export function percent(t: Tally): string | null {
  const r = rate(t);
  return r === null ? null : new Intl.NumberFormat(i18n.locale, { style: 'percent', maximumFractionDigits: 0 }).format(r);
}

export function shortDate(d: Date): string {
  return new Intl.DateTimeFormat(i18n.locale, { day: 'numeric', month: 'short' }).format(d);
}

export function dateTime(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : new Intl.DateTimeFormat(i18n.locale, { dateStyle: 'medium', timeStyle: 'short' }).format(d);
}

/** The text that identifies a question in a list (furigana notation). */
export function questionText(q: Question): string {
  if (q.format === 'ordering') return `${q.before ?? ''}＿＿${q.after ?? ''}`;
  return q.prompt ?? q.options.join(' / ');
}
