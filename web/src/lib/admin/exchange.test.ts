import { describe, expect, it } from 'vitest';
import type { ImportPreview } from '../repository';
import { applyOptions, canApply, conflicts, doneMessage, hasChanges, missingChoices } from './exchange';

function preview(over: Partial<ImportPreview> = {}): ImportPreview {
  return {
    token: 't',
    expires: '',
    items: [],
    media: [],
    missingMedia: [],
    problems: [],
    blocked: [],
    counts: { new: 1, updated: 0, unchanged: 0, skipped: 0 },
    ...over,
  };
}

const conflict = { name: 'map.svg', size: 10, status: 'conflict', suggestion: 'map-2.svg' } as const;

describe('import preview', () => {
  it('applies when something changes and nothing blocks', () => {
    expect(canApply(preview(), {})).toBe(true);
    expect(canApply(preview({ blocked: [{ file: 'a.yaml', line: 1, message: 'x' }] }), {})).toBe(false);
  });

  it('has nothing to do when all is unchanged', () => {
    const p = preview({ counts: { new: 0, updated: 0, unchanged: 4, skipped: 0 } });
    expect(hasChanges(p)).toBe(false);
    expect(canApply(p, {})).toBe(false);
    expect(hasChanges({ ...p, media: [{ name: 'a.png', size: 1, status: 'new' }] })).toBe(true);
  });

  it('needs a choice for every media conflict', () => {
    const p = preview({ media: [conflict, { name: 'b.png', size: 1, status: 'new' }] });
    expect(conflicts(p)).toEqual([conflict]);
    expect(missingChoices(p, {})).toEqual(['map.svg']);
    expect(canApply(p, {})).toBe(false);
    expect(canApply(p, { 'map.svg': 'keep-both' })).toBe(true);
  });

  it('asks for validOnly when items are skipped and sends conflict choices only', () => {
    const p = preview({ media: [conflict], counts: { new: 1, updated: 0, unchanged: 0, skipped: 2 } });
    expect(applyOptions(p, { 'map.svg': 'replace', 'other.png': 'skip' })).toEqual({ validOnly: true, media: { 'map.svg': 'replace' } });
    expect(applyOptions(preview(), {})).toEqual({ validOnly: false, media: {} });
  });

  it('reports the result as a message', () => {
    expect(doneMessage({ files: [], media: [], counts: { new: 3, updated: 1, unchanged: 0, skipped: 0 } })).toEqual({
      key: 'admin.import.done',
      params: { new: 3, updated: 1 },
    });
  });
});
