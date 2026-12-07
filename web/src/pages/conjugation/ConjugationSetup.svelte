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
  import SetupSection from './SetupSection.svelte';
  import { KINDS, isOn, kindProblem, levelsSummary, startReason, type Kind, type KindState } from './setup';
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
  let verbsEnabled = $state(last.verbs.enabled);
  let levels = $state<string[]>([...last.verbs.levels]);
  let forms = $state<VerbFormKey[]>([...last.verbs.forms]);
  let adjectivesEnabled = $state(last.adjectives.enabled);
  let adjectiveLevels = $state<string[]>([...last.adjectives.levels]);
  let adjectiveForms = $state<AdjectiveFormKey[]>([...last.adjectives.forms]);
  let count = $state<number>(last.count);
  let feedback = $state(last.feedback);

  // Sections start closed; one opens when its kind needs fixing.
  let open = $state<Record<Kind, boolean>>({ verbs: false, adjectives: false });
  let optionsOpen = $state(false);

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
      openProblems();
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

  const kinds = $derived<Record<Kind, KindState>>({
    verbs: { enabled: verbsEnabled, hasLists: total(verbCount) > 0, levels, forms },
    adjectives: { enabled: adjectivesEnabled, hasLists: total(adjectiveCount) > 0, levels: adjectiveLevels, forms: adjectiveForms },
  });

  function openProblems() {
    for (const k of KINDS) if (kindProblem(kinds[k])) open[k] = true;
  }

  const pool = $derived(
    load.kind === 'ready'
      ? drillPool(load.verbs, load.adjectives, {
          levels,
          forms: isOn(kinds.verbs) ? forms : [],
          adjectiveLevels,
          adjectiveForms: isOn(kinds.adjectives) ? adjectiveForms : [],
        })
      : [],
  );
  const countOk = $derived(isConjugationCount(count));
  const reason = $derived(startReason(kinds, countOk, pool.length));

  const summary = (k: KindState) =>
    k.hasLists
      ? `${levelsSummary(k.levels)} · ${i18n.t('conjugation.setup.formCount', { count: k.forms.length })}`
      : i18n.t('conjugation.setup.noLists');

  function start(e: SubmitEvent) {
    e.preventDefault();
    if (load.kind !== 'ready' || reason !== null) return;
    const ordered = (ls: string[]) => LEVELS.filter((l) => ls.includes(l));
    // A disabled kind keeps its choice for switching back on.
    const setup: ConjugationSetup = {
      verbs: { enabled: verbsEnabled, levels: ordered(levels), forms: [...forms] },
      adjectives: { enabled: adjectivesEnabled, levels: ordered(adjectiveLevels), forms: [...adjectiveForms] },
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

  <form class="setup" onsubmit={start}>
    <div class="card">
      <div class="switches" role="group" aria-label={i18n.t('conjugation.setup.kinds')}>
        {#each KINDS as k (k)}
          <label class={['switch', !kinds[k].hasLists && 'unavailable']}>
            <input
              type="checkbox"
              role="switch"
              checked={isOn(kinds[k])}
              disabled={!kinds[k].hasLists}
              onchange={(e) => {
                if (k === 'verbs') verbsEnabled = e.currentTarget.checked;
                else adjectivesEnabled = e.currentTarget.checked;
                openProblems();
              }}
            />
            <span>{i18n.t(k === 'verbs' ? 'conjugation.setup.kind.verb' : 'conjugation.setup.kind.adjective')}</span>
          </label>
        {/each}
      </div>

      <div class="bar">
        <label class="count">
          <span>{i18n.t('conjugation.setup.count')}</span>
          <input
            type="number"
            min="1"
            max={CONJUGATION_COUNT_MAX}
            step="1"
            bind:value={count}
            aria-invalid={!countOk}
            aria-describedby="{id}-status"
          />
        </label>
        <span class="available">
          {#if reason === null}
            {i18n.t('conjugation.setup.available', { count: pool.length })}
          {/if}
        </span>
        <button bind:this={startButton} type="submit" class="start" disabled={reason !== null} aria-describedby="{id}-status">
          {i18n.t('conjugation.setup.start')}
          <Kbd key="Enter" />
        </button>
      </div>
      <p id="{id}-status" class="reason" role="status">
        {#if reason !== null}{i18n.t(`conjugation.setup.${reason}`, { max: CONJUGATION_COUNT_MAX })}{/if}
      </p>
    </div>

    {#each KINDS as k (k)}
      {@const title = i18n.t(k === 'verbs' ? 'conjugation.setup.kind.verb' : 'conjugation.setup.kind.adjective')}
      {#if !kinds[k].hasLists}
        <SetupSection {title} summary={summary(kinds[k])} active={false} />
      {:else if k === 'verbs'}
        <KindBlock
          {title}
          active={isOn(kinds.verbs)}
          summary={summary(kinds.verbs)}
          counts={verbCount}
          countLabel={(n) => i18n.t('conjugation.setup.verbs', { count: n })}
          all={VERB_FORMS}
          bind:open={open.verbs}
          bind:levels
          bind:forms
        />
      {:else}
        <KindBlock
          {title}
          active={isOn(kinds.adjectives)}
          summary={summary(kinds.adjectives)}
          counts={adjectiveCount}
          countLabel={(n) => i18n.t('conjugation.setup.adjectives', { count: n })}
          all={ADJECTIVE_FORMS}
          bind:open={open.adjectives}
          bind:levels={adjectiveLevels}
          bind:forms={adjectiveForms}
        />
      {/if}
    {/each}

    <SetupSection
      title={i18n.t('conjugation.setup.options')}
      summary={i18n.t('conjugation.setup.options.summary', { feedback: i18n.t(`sprint.setup.feedback.${feedback}`) })}
      bind:open={optionsOpen}
    >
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
    </SetupSection>
  </form>
{/if}

<style>
  .intro h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .intro p {
    color: var(--color-text-muted);
  }

  .notice {
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-md);
    background: var(--color-surface);
  }

  .setup {
    display: grid;
    gap: var(--space-3);
    margin-top: var(--space-6);
  }

  .card {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .switches {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3) var(--space-6);
  }

  /* A checkbox drawn as a switch: track with a sliding knob. */
  .switch {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    font-weight: var(--font-weight-bold);
    cursor: pointer;
  }

  .switch input {
    appearance: none;
    position: relative;
    flex: none;
    width: 2.5rem;
    height: 1.5rem;
    margin: 0;
    border: var(--border-width) solid var(--color-border);
    border-radius: 999px;
    background: var(--color-bg);
    cursor: inherit;
    transition: background-color 0.15s;
  }

  .switch input::before {
    content: '';
    position: absolute;
    top: 50%;
    left: 0.2rem;
    width: 1rem;
    height: 1rem;
    border-radius: 50%;
    background: var(--color-text-muted);
    transform: translateY(-50%);
    transition: left 0.15s;
  }

  .switch input:checked {
    border-color: var(--color-primary);
    background: var(--color-primary);
  }

  .switch input:checked::before {
    left: calc(100% - 1.2rem);
    background: var(--color-on-primary);
  }

  .switch input:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
  }

  .switch.unavailable {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-4);
  }

  .count {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    font-weight: var(--font-weight-bold);
  }

  input[type='number'] {
    min-height: 2.5rem;
    width: 5rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
    font-weight: normal;
  }

  input[aria-invalid='true'] {
    border-color: var(--color-danger);
  }

  .available {
    flex: 1;
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .reason {
    margin: 0;
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .reason:empty {
    display: none;
  }

  .start {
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

  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  legend {
    margin-bottom: var(--space-2);
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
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

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
