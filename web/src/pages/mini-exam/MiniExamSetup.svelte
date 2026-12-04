<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import { i18n, type MessageKey } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type MiniExamSetup, type Section, type Settings } from '../../lib/repository';
  import { isMiniExamCount, MINI_EXAM_LIMITS, miniExamTotal, standardMiniExam } from '../../lib/repository/settings-store';
  import { loadPool, type Pool } from '../../lib/session/pool';
  import { defaultRng, newSessionId } from '../../lib/session/random';
  import { EXAM_COUNT_BY, filterUnits, levelsOf, poolSize, seenCounts, selectExam } from '../../lib/session/select';
  import { Session } from '../../lib/session/session.svelte';
  import { routeHref } from '../../lib/router/router.svelte';
  import { miniExam } from './state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();

  const repository = getRepository();
  const id = $props.id();

  type Load = { kind: 'loading' } | { kind: 'missing' } | { kind: 'error'; message: string } | ({ kind: 'ready' } & Pool);

  let load = $state<Load>({ kind: 'loading' });

  // The last used composition is the stored one; the level only lives for the visit.
  // svelte-ignore state_referenced_locally
  let setup = $state<MiniExamSetup>(copy(settings.miniExam));
  let level = $state<string>(miniExam.config?.level ?? '');

  let startButton = $state<HTMLButtonElement>();

  function copy(m: MiniExamSetup): MiniExamSetup {
    return { ...m, order: [...m.order] };
  }

  const unitLabel: Record<Section, MessageKey> = {
    vocabulary: 'miniExam.setup.unit.questions',
    grammar: 'miniExam.setup.unit.questions',
    reading: 'miniExam.setup.unit.passages',
    listening: 'miniExam.setup.unit.pieces',
  };

  async function fetchAll() {
    load = { kind: 'loading' };
    try {
      const pool = await loadPool(repository);
      load = pool ? { kind: 'ready', ...pool } : { kind: 'missing' };
    } catch (err) {
      load = { kind: 'error', message: err instanceof Error ? err.message : String(err) };
    }
  }

  $effect(() => {
    void fetchAll();
  });

  const levels = $derived(load.kind === 'ready' ? levelsOf(load.units) : []);

  function available(s: Section): number {
    if (load.kind !== 'ready') return 0;
    return poolSize(filterUnits(load.units, { section: s, level: level === '' ? null : level }), EXAM_COUNT_BY[s]);
  }

  const countsOk = $derived(setup.order.every((s) => isMiniExamCount(s, setup[s])) && miniExamTotal(setup) > 0);
  const usable = $derived(setup.order.reduce((n, s) => n + Math.min(isMiniExamCount(s, setup[s]) ? setup[s] : 0, available(s)), 0));
  const isStandard = $derived(JSON.stringify(setup) === JSON.stringify(standardMiniExam()));

  // A level that no longer exists falls back to "all levels".
  $effect(() => {
    if (level !== '' && load.kind === 'ready' && !levels.includes(level)) level = '';
  });

  $effect(() => {
    if (load.kind === 'ready') startButton?.focus();
  });

  function move(index: number, delta: -1 | 1) {
    const order = [...setup.order];
    const other = index + delta;
    const a = order[index];
    const b = order[other];
    if (a === undefined || b === undefined) return;
    order[index] = b;
    order[other] = a;
    setup.order = order;
  }

  function reset() {
    setup = standardMiniExam();
  }

  function start(e: SubmitEvent) {
    e.preventDefault();
    if (load.kind !== 'ready' || !countsOk || usable === 0) return;
    const chosen = copy($state.snapshot(setup));
    if (JSON.stringify(chosen) !== JSON.stringify(settings.miniExam)) onsettings({ miniExam: chosen });
    const lvl = level === '' ? null : level;
    const parts = selectExam(load.units, chosen, lvl, seenCounts(load.events), defaultRng);
    const session = new Session({
      id: newSessionId(),
      mode: 'mini_exam',
      feedback: 'end',
      units: parts.flatMap((p) => p.units),
      rng: defaultRng,
      audioPlays: settings.audioPlays,
    });
    miniExam.start(session, { level: lvl });
  }
</script>

<section class="intro">
  <h1>{i18n.t('miniExam.setup.title')}</h1>
  <p>{i18n.t('miniExam.setup.intro', { plays: settings.audioPlays })}</p>
</section>

{#if load.kind === 'loading'}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else if load.kind === 'missing'}
  <p role="alert">{i18n.t('home.backend.missing')}</p>
  <Button variant="secondary" onclick={fetchAll}>{i18n.t('home.retry')}</Button>
{:else if load.kind === 'error'}
  <p role="alert">{i18n.t('sprint.setup.error', { message: load.message })}</p>
  <Button variant="secondary" onclick={fetchAll}>{i18n.t('home.retry')}</Button>
{:else}
  {#if load.eventProblems.length > 0 || load.setProblems > 0}
    <p class="notice" role="status">
      {load.eventProblems.length > 0 ? i18n.t('sprint.setup.eventProblems') : i18n.t('home.problems')}
      <a href={routeHref('library')}>{i18n.t('home.problems.link')}</a>
    </p>
  {/if}

  <form class="card" onsubmit={start}>
    <div class="field">
      <label for="{id}-level">{i18n.t('sprint.setup.level')}</label>
      <select id="{id}-level" bind:value={level}>
        <option value="">{i18n.t('sprint.setup.allLevels')}</option>
        {#each levels as l (l)}
          <option value={l}>{l}</option>
        {/each}
      </select>
    </div>

    <fieldset>
      <legend>{i18n.t('miniExam.setup.sections')}</legend>
      <p class="muted" id="{id}-hint">{i18n.t('miniExam.setup.hint')}</p>
      <ol class="sections">
        {#each setup.order as s, i (s)}
          {@const avail = available(s)}
          {@const ok = isMiniExamCount(s, setup[s])}
          {@const name = i18n.t(`section.${s}`)}
          <li class="section">
            <label class="name" for="{id}-{s}">{name}</label>
            <span class="count">
              <input
                id="{id}-{s}"
                type="number"
                min="0"
                max={MINI_EXAM_LIMITS[s]}
                step="1"
                bind:value={setup[s]}
                aria-invalid={!ok}
                aria-describedby="{id}-{s}-info {id}-hint"
              />
              <span class="muted">{i18n.t(unitLabel[s])}</span>
            </span>
            <span id="{id}-{s}-info" class={['info', ok && setup[s] > avail && 'short']}>
              {#if !ok}
                {i18n.t('miniExam.setup.range', { max: MINI_EXAM_LIMITS[s] })}
              {:else if setup[s] > avail}
                {i18n.t('miniExam.setup.short', { count: avail })}
              {:else}
                {i18n.t('miniExam.setup.available', { count: avail })}
              {/if}
            </span>
            <span class="move">
              <button
                type="button"
                class="icon"
                onclick={() => move(i, -1)}
                disabled={i === 0}
                aria-label={i18n.t('miniExam.setup.moveUp', { section: name })}>↑</button
              >
              <button
                type="button"
                class="icon"
                onclick={() => move(i, 1)}
                disabled={i === setup.order.length - 1}
                aria-label={i18n.t('miniExam.setup.moveDown', { section: name })}>↓</button
              >
            </span>
          </li>
        {/each}
      </ol>
      <p class="reset">
        <Button variant="secondary" onclick={reset} disabled={isStandard}>{i18n.t('miniExam.setup.reset')}</Button>
      </p>
    </fieldset>

    <p class="available" role="status">
      {#if !countsOk}
        {i18n.t('miniExam.setup.invalid')}
      {:else if usable === 0}
        {i18n.t('sprint.setup.empty')}
      {/if}
    </p>

    <button bind:this={startButton} type="submit" class="start" disabled={!countsOk || usable === 0}>
      {i18n.t('miniExam.setup.start')}
      <Kbd key="Enter" />
    </button>
  </form>
{/if}

<style>
  .intro h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .intro p,
  .muted {
    color: var(--color-text-muted);
  }

  .muted {
    font-size: var(--font-size-sm);
  }

  .notice {
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-md);
    background: var(--color-surface);
  }

  .card {
    display: grid;
    gap: var(--space-4);
    margin-top: var(--space-6);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  legend {
    margin-bottom: var(--space-2);
    font-weight: var(--font-weight-bold);
  }

  fieldset > .muted {
    margin: 0 0 var(--space-3);
  }

  .sections {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .section {
    display: grid;
    grid-template-columns: minmax(7rem, 1fr) auto minmax(9rem, 1.5fr) auto;
    align-items: center;
    gap: var(--space-2) var(--space-4);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
  }

  .name {
    font-weight: var(--font-weight-bold);
  }

  .count {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
  }

  .info {
    font-size: var(--font-size-sm);
    color: var(--color-text-muted);
  }

  .info.short {
    color: var(--color-danger);
  }

  .move {
    display: inline-flex;
    gap: var(--space-1);
  }

  .icon {
    min-width: 2.25rem;
    min-height: 2.25rem;
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
    cursor: pointer;
  }

  .icon:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  .reset {
    margin: var(--space-3) 0 0;
  }

  .field {
    display: grid;
    gap: var(--space-1);
    justify-items: start;
  }

  .field label {
    font-weight: var(--font-weight-bold);
  }

  select,
  input[type='number'] {
    min-height: 2.5rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
  }

  select {
    min-width: 8rem;
  }

  input[type='number'] {
    width: 5rem;
  }

  input[aria-invalid='true'] {
    border-color: var(--color-danger);
  }

  .available {
    margin: 0;
  }

  .available:empty {
    display: none;
  }

  .start {
    justify-self: start;
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 2.75rem;
    padding: var(--space-2) var(--space-6);
    border: 0;
    border-radius: var(--radius-md);
    background: var(--color-primary);
    color: var(--color-on-primary);
    font: inherit;
    font-weight: var(--font-weight-bold);
    cursor: pointer;
  }

  .start:hover:not(:disabled) {
    background: var(--color-primary-hover);
  }

  .start:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  @media (max-width: 36rem) {
    .card {
      padding: var(--space-4);
    }

    .section {
      grid-template-columns: 1fr auto;
    }
  }
</style>
