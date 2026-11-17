// Import preview logic, kept out of the components for testing.
import { message, type Message } from '../i18n/i18n.svelte';
import type { ImportMedia, ImportOptions, ImportPreview, ImportResult, MediaChoice } from '../repository';

/** Media files that exist locally with other content: each needs a choice. */
export function conflicts(p: ImportPreview): ImportMedia[] {
  return p.media.filter((m) => m.status === 'conflict');
}

/** Whether applying would write anything. */
export function hasChanges(p: ImportPreview): boolean {
  return p.counts.new + p.counts.updated > 0 || p.media.some((m) => m.status === 'new' || m.status === 'conflict');
}

export function missingChoices(p: ImportPreview, choices: Readonly<Record<string, MediaChoice>>): string[] {
  return conflicts(p)
    .filter((m) => !choices[m.name])
    .map((m) => m.name);
}

export function canApply(p: ImportPreview, choices: Readonly<Record<string, MediaChoice>>): boolean {
  return p.blocked.length === 0 && hasChanges(p) && missingChoices(p, choices).length === 0;
}

/** The apply request: skipped items need consent (validOnly). */
export function applyOptions(p: ImportPreview, choices: Readonly<Record<string, MediaChoice>>): ImportOptions {
  const media: Record<string, MediaChoice> = {};
  for (const m of conflicts(p)) {
    const c = choices[m.name];
    if (c) media[m.name] = c;
  }
  return { validOnly: p.counts.skipped > 0, media };
}

export function doneMessage(r: ImportResult): Message {
  return message('admin.import.done', { new: r.counts.new, updated: r.counts.updated });
}
