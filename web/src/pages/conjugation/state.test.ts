import { describe, expect, it, vi } from 'vitest';
import { Drill } from '../../lib/conjugation/drill.svelte';
import { verbWord } from '../../lib/conjugation/word';
import type { StoredEvent, Verb } from '../../lib/repository';
import { DrillFlow } from './state.svelte';

const kaku: Verb = { id: 'v-kaku', verb: '書[か]く', class: 'godan', level: 'N5', meaning: { en: 'to write' }, tags: [], skip: [] };

function started(): { flow: DrillFlow; drill: Drill } {
  const flow = new DrillFlow();
  const drill = new Drill({
    id: 'sess0001',
    feedback: 'immediate',
    items: [
      { word: verbWord(kaku), list: 'a.yaml', language: 'en', form: 'te' },
      { word: verbWord(kaku), list: 'a.yaml', language: 'en', form: 'nai' },
    ],
  });
  flow.start(drill);
  return { flow, drill };
}

describe('DrillFlow', () => {
  it('evaluate writes one batch and shows the result', async () => {
    const { flow, drill } = started();
    drill.submit('かいて');
    const appendEvents = vi.fn<(e: StoredEvent[]) => Promise<void>>(() => Promise.resolve());
    await flow.evaluate({ appendEvents });
    expect(appendEvents).toHaveBeenCalledTimes(1);
    expect(appendEvents.mock.calls[0]?.[0].map((e) => e.result)).toEqual(['correct', 'unanswered']);
    expect(flow.phase).toMatchObject({ kind: 'result', save: { kind: 'saved' } });
    expect(drill.finished).toBe(true);
  });

  it('keeps the result after a failed save and retries', async () => {
    const { flow } = started();
    const failing = vi.fn<(e: StoredEvent[]) => Promise<void>>(() => Promise.reject(new Error('disk full')));
    await flow.evaluate({ appendEvents: failing });
    expect(flow.phase).toMatchObject({ kind: 'result', save: { kind: 'failed', message: 'disk full' } });
    const ok = vi.fn<(e: StoredEvent[]) => Promise<void>>(() => Promise.resolve());
    await flow.retrySave({ appendEvents: ok });
    expect(ok).toHaveBeenCalledTimes(1);
    expect(flow.phase).toMatchObject({ kind: 'result', save: { kind: 'saved' } });
  });

  it('discard writes nothing and returns to setup', () => {
    const { flow, drill } = started();
    flow.discard();
    expect(flow.phase).toEqual({ kind: 'setup' });
    expect(drill.finished).toBe(true);
  });
});
