<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import { Drill } from '../../lib/conjugation/drill.svelte';
  import { ADJECTIVE_FORMS, VERB_FORMS, type AdjectiveFormKey, type VerbFormKey } from '../../lib/conjugation/forms';
  import { drillPool, drillSeen, selectDrill } from '../../lib/conjugation/select';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type AdjectiveList, type ConjugationEvent, type ConjugationSetup, type Settings, type VerbList } from '../../lib/repository';
  import { CONJUGATION_COUNT_MAX, isConjugationCount } from '../../lib/repository/settings-store';
  import { routeHref } from '../../lib/router/router.svelte';
  import { defaultRng, newSessionId } from '../../lib/session/random';
  import KindBlock from './KindBlock.svelte';
  import { drillFlow } from './state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();

  const repository = getRepository();
  const id = $props.id();

  const LEVELS = ['N5', 'N4', 'N3', 'N2', 'N1'];

  type Load =
    | { kind: 'loading' }
    | { kind: 'error'; message: string }
    | { kind: 'ready'; verbs: VerbList[]; adjectives: AdjectiveList[]; events: ConjugationEvent[]; problems: number };

  let load = $state<Load>({ kind: 'loading' });

  // Preset: the last started drill, from settings.yaml.
  // svelte-ignore state_referenced_locally
  const last = settings.conjugation;
  let levels = $state<string[]>([...last.levels]);
  let forms = $state<VerbFormKey[]>([...last.forms]);
  let adjectiveLevels = $state<string[]>([...last.adjectiveLevels]);
  let adjectiveForms = $state<AdjectiveFormKey[]>([...last.adjectiveForms]);
  let count = $state<number>(last.count);
  let feedback = $state(last.feedback);

  let startButton = $state<HTMLButtonElement>();

  async function fetchAll() {
    load = { kind: 'loading' };
    try {
      const [verbs, adjectives, log] = await Promise.all([repository.listVerbs(), repository.listAdjectives(), repository.listEvents()]);
      load = {
        kind: 'ready',
        verbs: verbs.lists,
        adjectives: adjectives.lists,
        events: log.conjugation,
        problems: verbs.problems.length + adjectives.problems.length,
      };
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

  function perLevel(words: Iterable<{ level: string }>): Record<string, number> {
    const n: Record<string, number> = {};
    for (const w of words) n[w.level] = (n[w.level] ?? 0) + 1;
    return n;
  }
  const verbCount = $derived(load.kind === 'ready' ? perLevel(load.verbs.flatMap((l) => l.verbs)) : {});
  const adjectiveCount = $derived(load.kind === 'ready' ? perLevel(load.adjectives.flatMap((l) => l.adjectives)) : {});
  const total = (n: Record<string, number>) => Object.values(n).reduce((a, b) => a + b, 0);
  const pool = $derived(
    load.kind === 'ready' ? drillPool(load.verbs, load.adjectives, { levels, forms, adjectiveLevels, adjectiveForms }) : [],
  );
  const countOk = $derived(isConjugationCount(count));
  const canStart = $derived(pool.length > 0 && countOk);

  function start(e: SubmitEvent) {
    e.preventDefault();
    if (load.kind !== 'ready' || !canStart) return;
    const ordered = (ls: string[]) => LEVELS.filter((l) => ls.includes(l));
    // A kind without levels drills nothing: store it without forms, so the
    // setup stays valid (settings need levels for a kind with forms).
    const setup: ConjugationSetup = {
      levels: ordered(levels),
      forms: levels.length > 0 ? [...forms] : [],
      adjectiveLevels: ordered(adjectiveLevels),
      adjectiveForms: adjectiveLevels.length > 0 ? [...adjectiveForms] : [],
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

  {#if total(verbCount) + total(adjectiveCount) === 0}
    <p role="status">{i18n.t('conjugation.setup.noWords')}</p>
  {:else}
    <form class="card" onsubmit={start}>
      <!-- A kind without lists is hidden; its stored setup is kept. -->
      {#if total(verbCount) > 0}
        <KindBlock
          title={i18n.t('conjugation.setup.kind.verb')}
          counts={verbCount}
          countLabel={(n) => i18n.t('conjugation.setup.verbs', { count: n })}
          all={VERB_FORMS}
          bind:levels
          bind:forms
        />
      {/if}
      {#if total(adjectiveCount) > 0}
        <KindBlock
          title={i18n.t('conjugation.setup.kind.adjective')}
          counts={adjectiveCount}
          countLabel={(n) => i18n.t('conjugation.setup.adjectives', { count: n })}
          all={ADJECTIVE_FORMS}
          bind:levels={adjectiveLevels}
          bind:forms={adjectiveForms}
        />
      {/if}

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
