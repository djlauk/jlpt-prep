<!-- The right answer of a drill item, with the ending marked, after answering. -->
<script lang="ts">
  import Furigana from '../../lib/furigana/Furigana.svelte';
  import type { DrillAnswer, DrillEntry } from '../../lib/conjugation/drill.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';

  interface Props {
    entry: DrillEntry;
    answer: DrillAnswer;
  }

  let { entry, answer }: Props = $props();
</script>

<div class={['reveal', answer.result]}>
  <p class="verdict">{i18n.t(`sprint.verdict.${answer.result ?? 'unknown'}`)}</p>
  {#if answer.typed !== null && answer.result !== 'correct'}
    <p>
      <span class="muted">{i18n.t('conjugation.yourAnswer')}:</span>
      <span lang="ja">{answer.typed}</span>
    </p>
  {/if}
  <p>
    <span class="muted">{i18n.t('conjugation.answer')}:</span>
    {#each entry.conjugation.variants as v, i (i)}
      {#if i > 0}<span class="muted">・</span>{/if}<span lang="ja" class="answer"
        ><Furigana text={v.stem} /><strong class="ending">{v.suffix}</strong></span
      >
    {/each}
  </p>
  {#if answer.hint}
    <p class="hint">{i18n.t(`conjugation.hint.${answer.hint}`)}</p>
  {/if}
  {#if entry.conjugation.exception}
    <p class="muted">{i18n.t(`conjugation.exception.${entry.conjugation.exception}`)}</p>
  {/if}
</div>

<style>
  .reveal {
    padding: var(--space-3) var(--space-4);
    border-left: calc(var(--border-width) * 4) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
  }

  .reveal.correct {
    border-left-color: var(--color-success);
  }

  .reveal.wrong,
  .reveal.unknown {
    border-left-color: var(--color-danger);
  }

  .reveal p {
    margin: var(--space-1) 0;
  }

  .verdict {
    font-weight: var(--font-weight-bold);
  }

  .answer {
    font-size: var(--font-size-lg);
  }

  .ending {
    color: var(--color-primary);
  }

  .hint {
    font-weight: var(--font-weight-bold);
  }

  .muted {
    color: var(--color-text-muted);
  }
</style>
