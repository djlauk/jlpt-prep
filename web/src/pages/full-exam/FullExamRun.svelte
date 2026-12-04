<!--
  A running full exam: the current part with its clock, or the pause
  between parts. Saves a draft after every change, so a reload can continue it.
-->
<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Button from '../../lib/components/Button.svelte';
  import Dialog from '../../lib/components/Dialog.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type LangMap } from '../../lib/repository';
  import { formatClock, WARN_MS, type ExamRun } from '../../lib/session/exam.svelte';
  import { pickLanguage } from '../../lib/session/language';
  import SessionRun from '../../lib/sprint/SessionRun.svelte';
  import { fullExam } from './state.svelte';

  interface Props {
    run: ExamRun;
  }

  let { run }: Props = $props();

  const repository = getRepository();
  /** Seconds between saves of the time spent on screen. */
  const SAVE_EVERY = 5;

  let beat = $state(0);
  let saveFailed = $state(false);
  let confirmEnd = $state(false);
  let continueButton = $state<HTMLButtonElement>();

  const remaining = $derived((void beat, run.remaining()));
  const part = $derived(run.exam.parts[run.part]);
  const next = $derived(run.exam.parts[run.part + 1]);
  const nextCount = $derived(run.range(run.part + 1).to - run.range(run.part + 1).from);
  const flow = {
    evaluate: () => fullExam.evaluate(repository),
    discard: () => fullExam.discard(repository),
  };

  function title(map: LangMap | undefined): string {
    return pickLanguage(map, i18n.locale, i18n.locale)?.text ?? '';
  }

  async function save() {
    saveFailed = !(await fullExam.save(repository));
  }

  /** After a part ends: save the pause, or evaluate after the last part. */
  function afterPart() {
    if (run.phase === 'done') void fullExam.evaluate(repository);
    else void save();
  }

  function endPart() {
    run.endPart('user');
    afterPart();
  }

  function startNext() {
    if (run.continue()) void save();
  }

  onMount(() => {
    if (run.phase === 'done') {
      afterPart();
      return;
    }
    const timer = setInterval(() => {
      beat++;
      if (run.tick()) afterPart();
      else if (beat % SAVE_EVERY === 0) void save();
    }, 1000);
    const onhide = () => {
      if (document.visibilityState === 'hidden') void save();
    };
    document.addEventListener('visibilitychange', onhide);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', onhide);
      void save();
    };
  });

  $effect(() => {
    if (run.phase === 'pause') continueButton?.focus();
  });

  // Saves after every change (SPEC section 10): answers, position, plays, phase.
  // The timer above only adds the time spent on screen.
  $effect(() => {
    const s = run.session;
    void JSON.stringify([run.phase, run.part, s.index, s.plays, s.items.map((it) => [it.answer, it.draft, it.locked])]);
    untrack(() => void save());
  });

  function onbeforeunload(e: BeforeUnloadEvent) {
    void save();
    e.preventDefault();
  }

  function onpagehide() {
    void save();
  }
</script>

<svelte:window {onbeforeunload} {onpagehide} />

{#snippet clock()}
  <p class="part-info">
    <span class="part">{i18n.t('fullExam.run.part', { n: run.part + 1, total: run.parts, title: title(part?.title) })}</span>
    <span class={['clock', remaining <= WARN_MS && 'warn']} role="timer" aria-label={i18n.t('fullExam.run.timeLeft')}>
      {formatClock(remaining)}
    </span>
  </p>
{/snippet}

{#if saveFailed}
  <p class="notice" role="alert">{i18n.t('fullExam.run.saveFailed')}</p>
{/if}

{#if run.phase === 'part'}
  {#if remaining <= WARN_MS}
    <p class="notice warn" role="alert">{i18n.t('fullExam.run.warning', { minutes: Math.ceil(remaining / 60_000) })}</p>
  {/if}
  {#key run.part}
    <SessionRun
      session={run.session}
      {flow}
      bar={clock}
      onfinish={endPart}
      finishLabel={run.isLastPart ? i18n.t('fullExam.run.finishExam') : i18n.t('fullExam.run.endPart')}
    />
  {/key}
{:else if run.phase === 'pause'}
  <section class="pause card" aria-labelledby="pause-title">
    <h1 id="pause-title">
      {run.lastEnd === 'time' ? i18n.t('fullExam.pause.timeUp', { title: title(part?.title) }) : i18n.t('fullExam.pause.done', { title: title(part?.title) })}
    </h1>
    <p>{i18n.t('fullExam.pause.body')}</p>
    {#if next}
      <p class="next">
        {i18n.t('fullExam.pause.next', { title: title(next.title), minutes: next.minutes, count: nextCount })}
      </p>
    {/if}
    <div class="actions">
      <button bind:this={continueButton} type="button" class="start" onclick={startNext}>
        {i18n.t('fullExam.pause.start')}
        <Kbd key="Enter" />
      </button>
      <Button variant="secondary" onclick={() => (confirmEnd = true)}>{i18n.t('fullExam.pause.endExam')}</Button>
    </div>
  </section>
{:else}
  <p aria-busy="true">{i18n.t('result.saving')}</p>
{/if}

<Dialog open={confirmEnd} title={i18n.t('fullExam.abortDialog.title')} oncancel={() => (confirmEnd = false)}>
  <p>{i18n.t('fullExam.abortDialog.body')}</p>
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (confirmEnd = false)}>{i18n.t('sprint.keepGoing')}</Button>
    <Button
      onclick={() => {
        confirmEnd = false;
        void fullExam.evaluate(repository);
      }}>{i18n.t('sprint.abortDialog.evaluate')}</Button
    >
    <Button
      variant="secondary"
      onclick={() => {
        confirmEnd = false;
        void fullExam.discard(repository);
      }}>{i18n.t('sprint.abortDialog.discard')}</Button
    >
  {/snippet}
</Dialog>

<style>
  .part-info {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
    margin: 0 0 0 auto;
  }

  .part {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .clock {
    min-width: 4.5rem;
    padding: var(--space-1) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-surface);
    font-variant-numeric: tabular-nums;
    font-weight: var(--font-weight-bold);
    text-align: center;
  }

  .clock.warn {
    border-color: var(--color-danger);
    color: var(--color-danger);
  }

  .notice {
    margin: 0 0 var(--space-4);
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-md);
    background: var(--color-surface);
  }

  .card {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .pause h1 {
    margin: 0;
    font-size: var(--font-size-xl);
  }

  .pause p {
    margin: 0;
  }

  .next {
    font-weight: var(--font-weight-bold);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
    margin-top: var(--space-2);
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

  .start:hover {
    background: var(--color-primary-hover);
  }
</style>
