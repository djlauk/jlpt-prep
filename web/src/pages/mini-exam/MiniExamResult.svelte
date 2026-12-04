<!--
  Mini exam result: aggregates by section first, the questions only on
  request (SPEC section 10).
-->
<script lang="ts">
  import { tick } from 'svelte';
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import Table from '../../lib/components/Table.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository } from '../../lib/repository';
  import type { SaveState } from '../../lib/session/flow.svelte';
  import type { Session } from '../../lib/session/session.svelte';
  import ReviewList from '../../lib/sprint/ReviewList.svelte';
  import { miniExam } from './state.svelte';

  interface Props {
    session: Session;
    save: SaveState;
  }

  let { session, save }: Props = $props();

  const repository = getRepository();
  const counts = $derived(session.counts());
  const sections = $derived(session.countsBySection());

  let showDetails = $state(false);
  let againButton = $state<HTMLButtonElement>();
  let detailsHeading = $state<HTMLElement>();

  $effect(() => {
    againButton?.focus();
  });

  /** Share correct of the counted answers; unknown counts like wrong. */
  function rate(c: { correct: number; wrong: number; unknown: number }): string {
    const counted = c.correct + c.wrong + c.unknown;
    if (counted === 0) return '–';
    return new Intl.NumberFormat(i18n.locale, { style: 'percent', maximumFractionDigits: 0 }).format(c.correct / counted);
  }

  async function toggleDetails() {
    showDetails = !showDetails;
    if (showDetails) {
      await tick();
      detailsHeading?.focus();
    }
  }
</script>

<section class="intro">
  <h1>{i18n.t('miniExam.result.title')}</h1>
  <p class="summary">
    {i18n.t('result.summary', { correct: counts.correct, wrong: counts.wrong, unknown: counts.unknown })}
  </p>
</section>

<Table label={i18n.t('miniExam.result.bySection')}>
  {#snippet head()}
    <tr>
      <th scope="col">{i18n.t('sprint.setup.section')}</th>
      <th scope="col" class="num">{i18n.t('result.correct')}</th>
      <th scope="col" class="num">{i18n.t('result.wrong')}</th>
      <th scope="col" class="num">{i18n.t('result.unknown')}</th>
      <th scope="col" class="num">{i18n.t('miniExam.result.open')}</th>
      <th scope="col" class="num">{i18n.t('miniExam.result.rate')}</th>
    </tr>
  {/snippet}
  {#each sections as s (s.section)}
    <tr>
      <th scope="row">{i18n.t(`section.${s.section}`)}</th>
      <td class="num">{s.counts.correct}</td>
      <td class="num">{s.counts.wrong}</td>
      <td class="num">{s.counts.unknown}</td>
      <td class="num muted">{s.counts.unanswered}</td>
      <td class="num strong">{rate(s.counts)}</td>
    </tr>
  {/each}
  <tr class="total">
    <th scope="row">{i18n.t('miniExam.result.total')}</th>
    <td class="num">{counts.correct}</td>
    <td class="num">{counts.wrong}</td>
    <td class="num">{counts.unknown}</td>
    <td class="num muted">{counts.unanswered}</td>
    <td class="num strong">{rate(counts)}</td>
  </tr>
</Table>
{#if counts.unanswered > 0}
  <p class="muted">{i18n.t('result.unanswered', { count: counts.unanswered })}</p>
{/if}

<p class="save" role="status">
  {#if save.kind === 'saving'}
    {i18n.t('result.saving')}
  {:else if save.kind === 'saved'}
    {i18n.t('result.saved')}
  {:else}
    <span class="error">{i18n.t('result.saveFailed', { message: save.message })}</span>
  {/if}
</p>
{#if save.kind === 'failed'}
  <Button variant="secondary" onclick={() => void miniExam.retrySave(repository)}>{i18n.t('home.retry')}</Button>
{/if}

<div class="actions">
  <button bind:this={againButton} type="button" class="again" onclick={() => miniExam.restart()} disabled={save.kind === 'saving'}>
    {i18n.t('miniExam.result.again')}
    <Kbd key="Enter" />
  </button>
  <Button variant="secondary" onclick={toggleDetails} aria-expanded={showDetails} aria-controls="exam-details">
    {showDetails ? i18n.t('miniExam.result.hideDetails') : i18n.t('miniExam.result.showDetails')}
  </Button>
</div>

<section id="exam-details" class="review" hidden={!showDetails} aria-labelledby="exam-details-heading">
  {#if showDetails}
    <h2 id="exam-details-heading" tabindex="-1" bind:this={detailsHeading}>{i18n.t('result.review')}</h2>
    <ReviewList {session} />
  {/if}
</section>

<style>
  .intro h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .summary,
  .muted {
    color: var(--color-text-muted);
  }

  .num {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }

  .strong {
    font-weight: var(--font-weight-bold);
  }

  .total th,
  .total td {
    border-top: calc(var(--border-width) * 2) solid var(--color-border);
    font-weight: var(--font-weight-bold);
  }

  .save {
    min-height: 1.5em;
  }

  .error {
    color: var(--color-danger);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
    margin: var(--space-4) 0;
  }

  .again {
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

  .again:hover:not(:disabled) {
    background: var(--color-primary-hover);
  }

  .again:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .review h2 {
    font-size: var(--font-size-lg);
  }

  .review h2:focus {
    outline: none;
  }
</style>
