/**
 * Admin views below #/library, as route parameters:
 *   [set]                      set page
 *   [set, id]                  edit a question or group
 *   [set, '+question']         new single question
 *   [set, '+group']            new group (with its first question)
 *   [set, groupId, '+question'] new question in a group
 * IDs never start with '+', so the markers cannot clash.
 */
import { routeHref } from '../router/router.svelte';

export type AdminView =
  | { kind: 'set'; set: string }
  | { kind: 'edit'; set: string; id: string }
  | { kind: 'new-question'; set: string; groupId: string | null }
  | { kind: 'new-group'; set: string }
  | { kind: 'invalid' };

export function parseAdminView(params: readonly string[]): AdminView {
  const [set, a, b, ...rest] = params;
  if (!set || rest.length > 0) return { kind: 'invalid' };
  if (a === undefined) return { kind: 'set', set };
  if (b === undefined) {
    if (a === '+question') return { kind: 'new-question', set, groupId: null };
    if (a === '+group') return { kind: 'new-group', set };
    return a.startsWith('+') ? { kind: 'invalid' } : { kind: 'edit', set, id: a };
  }
  return b === '+question' && !a.startsWith('+') ? { kind: 'new-question', set, groupId: a } : { kind: 'invalid' };
}

export function adminHref(view: Exclude<AdminView, { kind: 'invalid' }>): string {
  switch (view.kind) {
    case 'set':
      return routeHref('library', view.set);
    case 'edit':
      return routeHref('library', view.set, view.id);
    case 'new-question':
      return view.groupId ? routeHref('library', view.set, view.groupId, '+question') : routeHref('library', view.set, '+question');
    case 'new-group':
      return routeHref('library', view.set, '+group');
  }
}
