<!-- Conjugation drill progress: overall value, per form, verbs to practise. -->
<script lang="ts">
  import Table from '../components/Table.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { ConjugationEvent, VerbList } from '../repository';
  import { conjugationStats, weakForms, weakVerbs } from './conjugation';
  import { percent } from './format';
  import { MIN_ANSWERS } from './stats';

  interface Props {
    /** Oldest first. */
    events: ConjugationEvent[];
    lists: VerbList[];
    statsWindow: number;
  }

  let { events, lists, statsWindow }: Props = $props();
  const id = $props.id();

  const stats = $derived(conjugationStats(events, statsWindow));
  const weakest = $derived(weakForms(stats));
  const verbs = $derived(weakVerbs(events, lists));
  const value = $derived(percent(stats.window));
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
      {weakest.map((f) => `${i18n.t(`conjugation.form.${f.form}`)} (${percent(f.window) ?? ''})`).join(', ')}
    </p>
  {/if}

  <Table label={i18n.t('progress.conjugation.forms')}>
    {#snippet head()}
      <tr>
        <th scope="col">{i18n.t('conjugation.result.form')}</th>
        <th scope="col">{i18n.t('progress.trend.rate')}</th>
        <th scope="col">{i18n.t('progress.trend.answers')}</th>
      </tr>
    {/snippet}
    {#each stats.forms as f (f.form)}
      <tr>
        <td>{i18n.t(`conjugation.form.${f.form}`)}</td>
        <td>{percent(f.window) ?? '–'}</td>
        <td>{f.overall.total}</td>
      </tr>
    {/each}
  </Table>

  <h3>{i18n.t('progress.conjugation.verbs')}</h3>
  {#if verbs.length === 0}
    <p>{i18n.t('progress.weak.none')}</p>
  {:else}
    <ul class="plain">
      {#each verbs as w (w.verb.id)}
        <li>
          <span lang="ja" class="verb"><Furigana text={w.verb.verb} /></span>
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

  .verb {
    font-size: var(--font-size-lg);
  }

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
