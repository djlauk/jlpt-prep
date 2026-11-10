<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import {
    getRepository,
    SECTIONS,
    type AnswerEvent,
    type FeedbackMode,
    type LoadProblem,
    type Section,
    type Settings,
  } from '../../lib/repository';
  import { isSprintCount, SPRINT_COUNT_MAX, SPRINT_COUNT_MIN } from '../../lib/repository/settings-store';
  import { defaultRng, newSessionId } from '../../lib/session/random';
  import { buildUnits, filterUnits, levelsOf, seenCounts, selectUnits, type Unit } from '../../lib/session/select';
  import { Session } from '../../lib/session/session.svelte';
  import { routeHref } from '../../lib/router/router.svelte';
  import { sprint } from './state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();

  const repository = getRepository();
  const id = $props.id();

  type Load =
    | { kind: 'loading' }
    | { kind: 'missing' }
    | { kind: 'error'; message: string }
    | { kind: 'ready'; units: Unit[]; events: AnswerEvent[]; eventProblems: LoadProblem[]; setProblems: number };

  let load = $state<Load>({ kind: 'loading' });

  // Preselect the last sprint's choices; the count defaults to the setting.
  const last = sprint.config;
  let section = $state<Section>(last?.section ?? 'vocabulary');
  let level = $state<string>(last?.level ?? '');
  // svelte-ignore state_referenced_locally
  let count = $state<number>(last?.count ?? settings.sprintCount);
  let feedback = $state<FeedbackMode>(last?.feedback ?? 'immediate');

  let startButton = $state<HTMLButtonElement>();

  async function fetchAll() {
    load = { kind: 'loading' };
    if (!(await repository.detectBackend())) {
      load = { kind: 'missing' };
      return;
    }
    try {
      const [library, log] = await Promise.all([repository.listSets(), repository.listEvents()]);
      const sets = await Promise.all(library.sets.map((s) => repository.getSet(s.id)));
      const units = buildUnits(sets);
      load = {
        kind: 'ready',
        units,
        events: log.events,
        eventProblems: log.problems,
        setProblems: library.problems.length,
      };
      if (!last) {
        const first = SECTIONS.find((s) => units.some((u) => u.section === s));
        if (first) section = first;
      }
    } catch (err) {
      load = { kind: 'error', message: err instanceof Error ? err.message : String(err) };
    }
  }

  $effect(() => {
    void fetchAll();
  });

  const sectionUnits = $derived(load.kind === 'ready' ? filterUnits(load.units, { section, level: null }) : []);
  const levels = $derived(levelsOf(sectionUnits));
  const pool = $derived(level === '' ? sectionUnits : sectionUnits.filter((u) => u.level === level));
  const available = $derived(pool.reduce((n, u) => n + u.questions.length, 0));
  const countOk = $derived(isSprintCount(count));

  function sectionCount(s: Section): number {
    if (load.kind !== 'ready') return 0;
    return filterUnits(load.units, { section: s, level: null }).reduce((n, u) => n + u.questions.length, 0);
  }

  // A level that the section does not have falls back to "all levels".
  $effect(() => {
    if (level !== '' && load.kind === 'ready' && !levels.includes(level)) level = '';
  });

  $effect(() => {
    if (load.kind === 'ready') startButton?.focus();
  });

  function start(e: SubmitEvent) {
    e.preventDefault();
    if (load.kind !== 'ready' || available === 0 || !countOk) return;
    if (count !== settings.sprintCount) onsettings({ sprintCount: count });
    const units = selectUnits(pool, seenCounts(load.events), count, defaultRng);
    const session = new Session({ id: newSessionId(), mode: 'sprint', feedback, units, rng: defaultRng });
    sprint.start(session, { section, level: level === '' ? null : level, count, feedback });
  }
</script>

<section class="intro">
  <h1>{i18n.t('sprint.setup.title')}</h1>
  <p>{i18n.t('sprint.setup.intro')}</p>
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
    <fieldset>
      <legend>{i18n.t('sprint.setup.section')}</legend>
      <div class="choices">
        {#each SECTIONS as s (s)}
          {@const n = sectionCount(s)}
          <label class={['choice', section === s && 'selected']}>
            <input type="radio" name="{id}-section" value={s} bind:group={section} disabled={n === 0} />
            <span>{i18n.t(`section.${s}`)}</span>
            <span class="muted">{n}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <div class="row">
      <div class="field">
        <label for="{id}-level">{i18n.t('sprint.setup.level')}</label>
        <select id="{id}-level" bind:value={level}>
          <option value="">{i18n.t('sprint.setup.allLevels')}</option>
          {#each levels as l (l)}
            <option value={l}>{l}</option>
          {/each}
        </select>
      </div>

      <div class="field">
        <label for="{id}-count">{i18n.t('sprint.setup.count')}</label>
        <input
          id="{id}-count"
          type="number"
          min={SPRINT_COUNT_MIN}
          max={SPRINT_COUNT_MAX}
          step="1"
          bind:value={count}
          aria-invalid={!countOk}
          aria-describedby="{id}-count-hint"
        />
        <span id="{id}-count-hint" class="muted">
          {i18n.t('sprint.setup.countHint', { min: SPRINT_COUNT_MIN, max: SPRINT_COUNT_MAX })}
        </span>
      </div>
    </div>

    <fieldset>
      <legend>{i18n.t('sprint.setup.feedback')}</legend>
      <div class="choices">
        <label class={['choice', feedback === 'immediate' && 'selected']}>
          <input type="radio" name="{id}-feedback" value="immediate" bind:group={feedback} />
          <span>{i18n.t('sprint.setup.feedback.immediate')}</span>
        </label>
        <label class={['choice', feedback === 'end' && 'selected']}>
          <input type="radio" name="{id}-feedback" value="end" bind:group={feedback} />
          <span>{i18n.t('sprint.setup.feedback.end')}</span>
        </label>
      </div>
    </fieldset>

    <p class="available" role="status">
      {available === 0 ? i18n.t('sprint.setup.empty') : i18n.t('sprint.setup.available', { count: available })}
    </p>

    <button bind:this={startButton} type="submit" class="start" disabled={available === 0 || !countOk}>
      {i18n.t('sprint.setup.start')}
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

  .choices {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .choice {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
    cursor: pointer;
  }

  .choice.selected {
    border-color: var(--color-primary);
    box-shadow: inset 0 0 0 1px var(--color-primary);
  }

  .choice:has(input:disabled) {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-4) var(--space-8);
  }

  .field {
    display: grid;
    gap: var(--space-1);
  }

  .field label {
    font-weight: var(--font-weight-bold);
  }

  select,
  input[type='number'] {
    min-height: 2.5rem;
    min-width: 8rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
  }

  input[aria-invalid='true'] {
    border-color: var(--color-danger);
  }

  .available {
    margin: 0;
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

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
