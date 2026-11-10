import { describe, expect, it, vi } from 'vitest';
import type { AnswerEvent } from '../../lib/repository';
import { seededRng } from '../../lib/session/random';
import { buildUnits } from '../../lib/session/select';
import { Session } from '../../lib/session/session.svelte';
import { choice, set } from '../../lib/session/test-fixtures';
import { sprint, type SprintConfig } from './state.svelte';

const config: SprintConfig = { section: 'grammar', level: null, count: 2, feedback: 'end' };

function startSprint(): Session {
  const units = buildUnits([set('a.yaml', [choice('q1'), choice('q2')])]);
  const session = new Session({ id: 'sess0001', mode: 'sprint', feedback: 'end', units, rng: seededRng(1) });
  sprint.start(session, config);
  return session;
}

describe('sprint state', () => {
  it('evaluate writes one batch and shows the result', async () => {
    const session = startSprint();
    session.choose(1);
    const appendEvents = vi.fn<(e: AnswerEvent[]) => Promise<void>>(() => Promise.resolve());
    await sprint.evaluate({ appendEvents });
    expect(appendEvents).toHaveBeenCalledTimes(1);
    expect(appendEvents.mock.calls[0]?.[0]).toHaveLength(2);
    expect(sprint.phase).toMatchObject({ kind: 'result', save: { kind: 'saved' } });
    expect(sprint.config).toEqual(config);
  });

  it('discard writes nothing and returns to setup', async () => {
    startSprint();
    const appendEvents = vi.fn<(e: AnswerEvent[]) => Promise<void>>(() => Promise.resolve());
    await sprint.discard({ appendEvents });
    expect(appendEvents).not.toHaveBeenCalled();
    expect(sprint.phase.kind).toBe('setup');
  });

  it('reports a failed save and retries it', async () => {
    startSprint();
    const failing = vi.fn<(e: AnswerEvent[]) => Promise<void>>(() => Promise.reject(new Error('offline')));
    await sprint.evaluate({ appendEvents: failing });
    expect(sprint.phase).toMatchObject({ kind: 'result', save: { kind: 'failed', message: 'offline' } });

    const ok = vi.fn<(e: AnswerEvent[]) => Promise<void>>(() => Promise.resolve());
    await sprint.retrySave({ appendEvents: ok });
    expect(ok).toHaveBeenCalledTimes(1);
    expect(ok.mock.calls[0]?.[0].map((e) => e.result)).toEqual(['unanswered', 'unanswered']);
    expect(sprint.phase).toMatchObject({ kind: 'result', save: { kind: 'saved' } });
  });
});
