<!-- Conjugation drill progress: overall value, per form and kind, words to practise. -->
<script lang="ts">
  import Table from '../components/Table.svelte';
  import type { WordKind } from '../conjugation/forms';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { AdjectiveList, ConjugationEvent, VerbList } from '../repository';
  import { conjugationStats, weakForms, weakWords, type FormStats } from './conjugation';
  import { percent } from './format';
  import { MIN_ANSWERS } from './stats';

  interface Props {
    /** Oldest first. */
    events: ConjugationEvent[];
    verbLists: VerbList[];
    adjectiveLists: AdjectiveList[];
    statsWindow: number;
  }

  let { events, verbLists, adjectiveLists, statsWindow }: Props = $props();
  const id = $props.id();

  const KINDS: WordKind[] = ['verb', 'adjective'];

  const stats = $derived(conjugationStats(events, statsWindow));
  const weakest = $derived(weakForms(stats));
  const words = $derived(weakWords(events, verbLists, adjectiveLists));
  const value = $derived(percent(stats.window));

  /** Form name; adjective forms marked, since verbs have forms of the same name. */
  function formName(f: Pick<FormStats, 'form' | 'kind'>): string {
    const name = i18n.t(`conjugation.form.${f.form}`);
    return f.kind === 'adjective' ? i18n.t('progress.conjugation.adjectiveForm', { form: name }) : name;
  }
</script>

<section class="card" aria-labelledby="{id}-heading">
  <h2 id="{id}-heading">{i18n.t('progress.conjugation.heading')}</h2>
  <p class="value">
    {#if value}
      <strong>{value}</strong>
      <span class="muted">{i18n.t('progress.window', { count: stats.window.total, size: statsWindow })}</span>
    {:else}
      <strong>{i18n.t('progress.notEnough')}</strong>
      <span class="muted">{i18n.t('progress.notEnoughHint', { count: stats.overall.total, min: MIN_ANSWERS })}</span>
    {/if}
  </p>

  {#if weakest.length > 0}
    <p>
      <span class="muted">{i18n.t('progress.conjugation.weakest')}:</span>
      {weakest.map((f) => `${formName(f)} (${percent(f.window) ?? ''})`).join(', ')}
    </p>
  {/if}

  {#each KINDS as kind (kind)}
    {@const rows = stats.forms.filter((f) => f.kind === kind)}
    {#if rows.length > 0}
      <Table label={i18n.t(`progress.conjugation.forms.${kind}`)}>
        {#snippet head()}
          <tr>
            <th scope="col">{i18n.t('conjugation.result.form')}</th>
            <th scope="col">{i18n.t('progress.trend.rate')}</th>
            <th scope="col">{i18n.t('progress.trend.answers')}</th>
          </tr>
        {/snippet}
        {#each rows as f (f.form)}
          <tr>
            <td>{i18n.t(`conjugation.form.${f.form}`)}</td>
            <td>{percent(f.window) ?? '–'}</td>
            <td>{f.overall.total}</td>
          </tr>
        {/each}
      </Table>
    {/if}
  {/each}

  <h3>{i18n.t('progress.conjugation.words')}</h3>
  {#if words.length === 0}
    <p>{i18n.t('progress.weak.none')}</p>
  {:else}
    <ul class="plain">
      {#each words as w (w.word.id)}
        <li>
          <span lang="ja" class="word"><Furigana text={w.word.text} /></span>
          {#if w.missed.length > 0}
            <span class="muted">{w.missed.map((k) => i18n.t(`conjugation.form.${k}`)).join(', ')}</span>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .card {
    margin-top: var(--space-6);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  h2 {
    margin-top: 0;
    font-size: var(--font-size-lg);
  }

  h3 {
    font-size: var(--font-size-md);
  }

  .value strong {
    font-size: var(--font-size-xl);
    margin-right: var(--space-2);
  }

  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .plain {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .plain li {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-3);
    padding: var(--space-2) 0;
    border-bottom: var(--border-width) solid var(--color-border);
  }

  .word {
    font-size: var(--font-size-lg);
  }

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
