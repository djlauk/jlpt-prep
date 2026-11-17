<!-- Progress of one section: main value, counts, states, weekly trend. -->
<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import type { Section } from '../repository';
  import { percent } from './format';
  import { MIN_ANSWERS, type SectionStats, type StateCounts, type Week } from './stats';
  import TrendChart from './TrendChart.svelte';

  interface Props {
    stats: SectionStats;
    states: StateCounts;
    weeks: Week[];
    windowSize: number;
  }

  let { stats, states, weeks, windowSize }: Props = $props();
  const id = $props.id();
  const name = $derived(i18n.t(`section.${stats.section satisfies Section}`));
  const main = $derived(percent(stats.window));
  const overall = $derived(percent(stats.overall));
</script>

<section class="card" aria-labelledby="{id}-h">
  <h2 id="{id}-h">{name}</h2>
  {#if main !== null}
    <p class="value">{main}</p>
    <p class="muted">{i18n.t('progress.window', { count: stats.window.total, size: windowSize })}</p>
  {:else}
    <p class="value none">{i18n.t('progress.notEnough')}</p>
    <p class="muted">{i18n.t('progress.notEnoughHint', { count: stats.window.total, min: MIN_ANSWERS })}</p>
  {/if}
  {#if stats.window.total > 0}
    <p class="tally">
      {i18n.t('progress.tally', { correct: stats.window.correct, wrong: stats.window.wrong, unknown: stats.window.unknown })}
    </p>
  {/if}
  {#if stats.overall.total > stats.window.total}
    <p class="muted">{i18n.t('progress.overall', { rate: overall ?? '–', count: stats.overall.total })}</p>
  {/if}
  <p class="states">
    <span class="state solid">{i18n.t('progress.state.solid')}: {states.solid}</span>
    <span class="state shaky">{i18n.t('progress.state.shaky')}: {states.shaky}</span>
    <span class="state new">{i18n.t('progress.state.new')}: {states.new}</span>
  </p>
  <TrendChart {weeks} label={i18n.t('progress.trend.label', { section: name })} />
</section>

<style>
  .card {
    display: grid;
    align-content: start;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-4);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  h2 {
    margin: 0;
    font-size: var(--font-size-lg);
  }

  p {
    margin: 0;
  }

  .value {
    font-size: var(--font-size-xl);
    font-weight: var(--font-weight-bold);
  }

  .value.none {
    font-size: var(--font-size-md);
    color: var(--color-text-muted);
  }

  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .states {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    margin: var(--space-2) 0;
    font-size: var(--font-size-sm);
  }

  .state::before {
    content: '';
    display: inline-block;
    width: 0.6em;
    height: 0.6em;
    margin-right: 0.3em;
    border-radius: 50%;
    background: currentColor;
  }

  .solid::before {
    background: var(--color-success);
  }

  .shaky::before {
    background: var(--color-danger);
  }

  .new::before {
    background: var(--color-border);
  }
</style>
