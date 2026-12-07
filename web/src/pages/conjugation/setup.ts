/**
 * Rules of the conjugation setup page that need no DOM: when a kind is
 * drilled, why Start is disabled, and what a section header summarizes.
 */

export type Kind = 'verbs' | 'adjectives';

export const KINDS: readonly Kind[] = ['verbs', 'adjectives'];

/** One kind as the page holds it. */
export interface KindState {
  /** The stored switch. A kind without lists keeps it, but is not drilled. */
  enabled: boolean;
  /** Whether any list of this kind loaded. */
  hasLists: boolean;
  levels: readonly string[];
  forms: readonly string[];
}

/** The kind is drilled: switched on and has lists. */
export function isOn(k: KindState): boolean {
  return k.enabled && k.hasLists;
}

export type KindProblem = 'noLevel' | 'noForm';

/** What keeps an active kind from being drilled, if anything. */
export function kindProblem(k: KindState): KindProblem | null {
  if (!isOn(k)) return null;
  if (k.levels.length === 0) return 'noLevel';
  if (k.forms.length === 0) return 'noForm';
  return null;
}

/** Why Start is disabled: an i18n key below conjugation.setup, or null. */
export type StartReason =
  | 'noLists'
  | 'reason.noneEnabled'
  | `reason.${Kind}.${KindProblem}`
  | 'reason.count'
  | 'reason.empty';

export function startReason(kinds: Record<Kind, KindState>, countOk: boolean, poolSize: number): StartReason | null {
  if (!KINDS.some((k) => kinds[k].hasLists)) return 'noLists';
  if (!KINDS.some((k) => isOn(kinds[k]))) return 'reason.noneEnabled';
  for (const k of KINDS) {
    const p = kindProblem(kinds[k]);
    if (p) return `reason.${k}.${p}`;
  }
  if (!countOk) return 'reason.count';
  if (poolSize === 0) return 'reason.empty';
  return null;
}

/** Levels in JLPT order, comma-separated; a dash if none. */
export function levelsSummary(levels: readonly string[]): string {
  const order = ['N5', 'N4', 'N3', 'N2', 'N1'];
  const sorted = order.filter((l) => levels.includes(l));
  return sorted.length > 0 ? sorted.join(', ') : '–';
}
