<!--
  Full exam result: estimated points per scoring section with pass marks,
  results by section, the questions on request (SPEC sections 10 and 11).
-->
<script lang="ts">
  import { tick } from 'svelte';
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import Table from '../../lib/components/Table.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type Exam, type LangMap } from '../../lib/repository';
  import type { SaveState } from '../../lib/session/flow.svelte';
  import { scoreExam } from '../../lib/session/fullexam';
  import { pickLanguage } from '../../lib/session/language';
  import type { Session } from '../../lib/session/session.svelte';
  import ReviewList from '../../lib/sprint/ReviewList.svelte';
  import { fullExam } from './state.svelte';

  interface Props {
    exam: Exam;
    session: Session;
    save: SaveState;
  }

  let { exam, session, save }: Props = $props();

  const repository = getRepository();
  const counts = $derived(session.counts());
  const sections = $derived(session.countsBySection());
  const score = $derived(scoreExam(exam, session.items.map((it) => ({ section: it.question.section, result: session.result(it) }))));

  let showDetails = $state(false);
  let againButton = $state<HTMLButtonElement>();
  let detailsHeading = $state<HTMLElement>();

  $effect(() => {
    againButton?.focus();
  });

  function title(map: LangMap): string {
    return pickLanguage(map, i18n.locale, i18n.locale)?.text ?? '';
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
  <h1>{i18n.t('fullExam.result.title')}</h1>
  <p class={['verdict', score.passed ? 'pass' : 'fail']}>
    {score.passed ? i18n.t('fullExam.result.passed') : i18n.t('fullExam.result.failed')}
  </p>
  <p class="muted">{i18n.t('fullExam.result.simulation')}</p>
</section>

<h2>{i18n.t('fullExam.result.points')}</h2>
<Table label={i18n.t('fullExam.result.points')}>
  {#snippet head()}
    <tr>
      <th scope="col">{i18n.t('fullExam.result.scoringSection')}</th>
      <th scope="col" class="num">{i18n.t('fullExam.result.estimated')}</th>
      <th scope="col" class="num">{i18n.t('fullExam.result.passMark')}</th>
      <th scope="col">{i18n.t('fullExam.result.status')}</th>
    </tr>
  {/snippet}
  {#each score.sections as s (s.scoring.id)}
    <tr>
      <th scope="row">{title(s.scoring.title)}</th>
      <td class="num strong">{i18n.t('fullExam.result.pointsOf', { points: s.points, max: s.scoring.max })}</td>
      <td class="num">{s.scoring.pass}</td>
      <td class={s.passed ? 'pass' : 'fail'}>{s.passed ? i18n.t('fullExam.result.reached') : i18n.t('fullExam.result.missed')}</td>
    </tr>
  {/each}
  <tr class="total">
    <th scope="row">{i18n.t('miniExam.result.total')}</th>
    <td class="num">{i18n.t('fullExam.result.pointsOf', { points: score.points, max: score.max })}</td>
    <td class="num">{score.passTotal}</td>
    <td class={score.points >= score.passTotal ? 'pass' : 'fail'}>
      {score.points >= score.passTotal ? i18n.t('fullExam.result.reached') : i18n.t('fullExam.result.missed')}
    </td>
  </tr>
</Table>

<h2>{i18n.t('miniExam.result.bySection')}</h2>
<Table label={i18n.t('miniExam.result.bySection')}>
  {#snippet head()}
    <tr>
      <th scope="col">{i18n.t('sprint.setup.section')}</th>
      <th scope="col" class="num">{i18n.t('result.correct')}</th>
      <th scope="col" class="num">{i18n.t('result.wrong')}</th>
      <th scope="col" class="num">{i18n.t('result.unknown')}</th>
      <th scope="col" class="num">{i18n.t('miniExam.result.open')}</th>
    </tr>
  {/snippet}
  {#each sections as s (s.section)}
    <tr>
      <th scope="row">{i18n.t(`section.${s.section}`)}</th>
      <td class="num">{s.counts.correct}</td>
      <td class="num">{s.counts.wrong}</td>
      <td class="num">{s.counts.unknown}</td>
      <td class="num muted">{s.counts.unanswered}</td>
    </tr>
  {/each}
</Table>
{#if counts.unanswered > 0}
  <p class="muted">{i18n.t('fullExam.result.unanswered', { count: counts.unanswered })}</p>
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
  <Button variant="secondary" onclick={() => void fullExam.flow.retrySave(repository)}>{i18n.t('home.retry')}</Button>
{/if}

<div class="actions">
  <button bind:this={againButton} type="button" class="again" onclick={() => fullExam.restart()} disabled={save.kind === 'saving'}>
    {i18n.t('fullExam.result.again')}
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

  h2 {
    margin: var(--space-6) 0 var(--space-2);
    font-size: var(--font-size-lg);
  }

  .verdict {
    font-size: var(--font-size-lg);
    font-weight: var(--font-weight-bold);
  }

  .muted {
    color: var(--color-text-muted);
  }

  .pass {
    color: var(--color-success);
  }

  .fail {
    color: var(--color-danger);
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
