<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import { Drill } from '../../lib/conjugation/drill.svelte';
  import { VERB_FORMS as FORMS, isVerbFormKey, type FormKey, type FormLevel } from '../../lib/conjugation/forms';
  import { drillPool, drillSeen, selectDrill } from '../../lib/conjugation/select';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type ConjugationEvent, type Settings, type VerbList } from '../../lib/repository';
  import { CONJUGATION_COUNT_MAX, isConjugationCount } from '../../lib/repository/settings-store';
  import { routeHref } from '../../lib/router/router.svelte';
  import { defaultRng, newSessionId } from '../../lib/session/random';
  import { drillFlow } from './state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();

  const repository = getRepository();
  const id = $props.id();

  const LEVELS = ['N5', 'N4', 'N3', 'N2', 'N1'];
  const FORM_LEVELS: FormLevel[] = ['N5', 'N4'];

  type Load =
    | { kind: 'loading' }
    | { kind: 'error'; message: string }
    | { kind: 'ready'; lists: VerbList[]; events: ConjugationEvent[]; problems: number };

  let load = $state<Load>({ kind: 'loading' });

  // Preset: the last started drill, from settings.yaml.
  // svelte-ignore state_referenced_locally
  const last = settings.conjugation;
  let levels = $state<string[]>([...last.levels]);
  let forms = $state<FormKey[]>([...last.forms]);
  let count = $state<number>(last.count);
  let feedback = $state(last.feedback);

  let startButton = $state<HTMLButtonElement>();

  async function fetchAll() {
    load = { kind: 'loading' };
    try {
      const [verbs, log] = await Promise.all([repository.listVerbs(), repository.listEvents()]);
      load = { kind: 'ready', lists: verbs.lists, events: log.conjugation, problems: verbs.problems.length };
    } catch (err) {
      load = { kind: 'error', message: err instanceof Error ? err.message : String(err) };
    }
  }

  $effect(() => {
    void fetchAll();
  });

  $effect(() => {
    if (load.kind === 'ready') startButton?.focus();
  });

  const verbCount = $derived.by(() => {
    const n: Record<string, number> = {};
    if (load.kind !== 'ready') return n;
    for (const l of load.lists) for (const v of l.verbs) n[v.level] = (n[v.level] ?? 0) + 1;
    return n;
  });
  const totalVerbs = $derived(Object.values(verbCount).reduce((a, b) => a + b, 0));
  const pool = $derived(load.kind === 'ready' ? drillPool(load.lists, { levels, forms }) : []);
  const countOk = $derived(isConjugationCount(count));
  const canStart = $derived(pool.length > 0 && countOk);

  // Keep the order of FORMS, whatever order the boxes were ticked in.
  function setForms(keys: Iterable<FormKey>) {
    const set = new Set(keys);
    forms = FORMS.filter((f) => set.has(f.key)).map((f) => f.key);
  }

  function toggleLevelForms(level: FormLevel, on: boolean) {
    const these = FORMS.filter((f) => f.level === level).map((f) => f.key);
    setForms(on ? [...forms, ...these] : forms.filter((k) => !these.includes(k)));
  }

  function start(e: SubmitEvent) {
    e.preventDefault();
    if (load.kind !== 'ready' || !canStart) return;
    const setup = {
      ...last,
      levels: LEVELS.filter((l) => levels.includes(l)),
      forms: [...forms].filter(isVerbFormKey),
      count,
      feedback,
    };
    if (JSON.stringify(setup) !== JSON.stringify(settings.conjugation)) onsettings({ conjugation: setup });
    const items = selectDrill(pool, drillSeen(load.events), count, defaultRng);
    drillFlow.start(new Drill({ id: newSessionId(), feedback, items }));
  }
</script>

<section class="intro">
  <h1>{i18n.t('conjugation.setup.title')}</h1>
  <p>{i18n.t('conjugation.setup.intro')}</p>
</section>

{#if load.kind === 'loading'}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else if load.kind === 'error'}
  <p role="alert">{i18n.t('conjugation.setup.error', { message: load.message })}</p>
  <Button variant="secondary" onclick={fetchAll}>{i18n.t('home.retry')}</Button>
{:else}
  {#if load.problems > 0}
    <p class="notice" role="status">
      {i18n.t('home.problems')}
      <a href={routeHref('library')}>{i18n.t('home.problems.link')}</a>
    </p>
  {/if}

  {#if totalVerbs === 0}
    <p role="status">{i18n.t('conjugation.setup.noVerbs')}</p>
  {:else}
    <form class="card" onsubmit={start}>
      <fieldset>
        <legend>{i18n.t('conjugation.setup.levels')}</legend>
        <div class="choices">
          {#each LEVELS as l (l)}
            {@const n = verbCount[l] ?? 0}
            <label class={['choice', levels.includes(l) && 'selected']}>
              <input type="checkbox" name="{id}-level" value={l} bind:group={levels} disabled={n === 0} />
              <span>{l}</span>
              <span class="muted">{i18n.t('conjugation.setup.verbs', { count: n })}</span>
            </label>
          {/each}
        </div>
      </fieldset>

      {#each FORM_LEVELS as fl (fl)}
        {@const these = FORMS.filter((f) => f.level === fl)}
        {@const all = these.every((f) => forms.includes(f.key))}
        <fieldset>
          <legend>{i18n.t('conjugation.setup.forms', { level: fl })}</legend>
          <label class="all">
            <input type="checkbox" checked={all} onchange={(e) => toggleLevelForms(fl, e.currentTarget.checked)} />
            <span>{i18n.t('conjugation.setup.allForms', { level: fl })}</span>
          </label>
          <div class="choices">
            {#each these as f (f.key)}
              <label class={['choice', forms.includes(f.key) && 'selected']}>
                <input
                  type="checkbox"
                  checked={forms.includes(f.key)}
                  onchange={(e) => setForms(e.currentTarget.checked ? [...forms, f.key] : forms.filter((k) => k !== f.key))}
                />
                <span>{i18n.t(`conjugation.form.${f.key}`)}</span>
                <span class="muted" lang="ja">{f.pattern}</span>
              </label>
            {/each}
          </div>
        </fieldset>
      {/each}

      <div class="field">
        <label for="{id}-count">{i18n.t('conjugation.setup.count')}</label>
        <input
          id="{id}-count"
          type="number"
          min="1"
          max={CONJUGATION_COUNT_MAX}
          step="1"
          bind:value={count}
          aria-invalid={!countOk}
          aria-describedby="{id}-count-hint"
        />
        <span id="{id}-count-hint" class="muted">{i18n.t('conjugation.setup.countHint', { max: CONJUGATION_COUNT_MAX })}</span>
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
        {pool.length === 0 ? i18n.t('conjugation.setup.empty') : i18n.t('conjugation.setup.available', { count: pool.length })}
      </p>

      <button bind:this={startButton} type="submit" class="start" disabled={!canStart}>
        {i18n.t('conjugation.setup.start')}
        <Kbd key="Enter" />
      </button>
    </form>
  {/if}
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

  .all {
    display: inline-flex;
    gap: var(--space-2);
    margin-bottom: var(--space-2);
    cursor: pointer;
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

  .field {
    display: grid;
    gap: var(--space-1);
    justify-items: start;
  }

  .field label {
    font-weight: var(--font-weight-bold);
  }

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
