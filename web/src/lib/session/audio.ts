// Audio play limit (SPEC section 10): a play starts when audio starts from
// the beginning; pause and resume stay within the same play.

export interface PlayerState {
  paused: boolean;
  /** At the start: never played, or reset. */
  atStart: boolean;
  ended: boolean;
}

/** Whether this action starts a new play (and so uses one up). */
export function startsPlay(action: 'toggle' | 'restart', s: PlayerState): boolean {
  if (action === 'restart') return true;
  return s.paused && (s.atStart || s.ended);
}

/**
 * Which buttons work. left null: unlimited. With no plays left, only
 * resuming or pausing the current play works.
 */
export function playerControls(left: number | null, s: PlayerState): { toggle: boolean; restart: boolean } {
  if (left === null || left > 0) return { toggle: true, restart: true };
  return { toggle: !startsPlay('toggle', s), restart: false };
}
