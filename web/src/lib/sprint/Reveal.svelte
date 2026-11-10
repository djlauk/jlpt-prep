<!-- Correct answer, explanation, and reference after answering. -->
<script lang="ts">
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { Question, Result } from '../repository';
  import { pickLanguage } from '../session/language';

  interface Props {
    question: Question;
    result: Result;
    defaultLanguage: string;
    /** Show the verdict line. */
    verdict?: boolean;
  }

  let { question, result, defaultLanguage, verdict = true }: Props = $props();

  const explanation = $derived(pickLanguage(question.explanation, i18n.locale, defaultLanguage));
  const isLink = $derived(/^https?:\/\//.test(question.reference ?? ''));
  const correctText = $derived(
    question.format === 'choice'
      ? (question.options[question.answer - 1] ?? '')
      : [question.before ?? '', ...question.tokens, question.after ?? ''].join(''),
  );
</script>

<div class={['reveal', result]}>
  {#if verdict}
    <p class="verdict">{i18n.t(`sprint.verdict.${result}`)}</p>
  {/if}
  {#if result !== 'correct'}
    <p>
      <span class="muted">{i18n.t('sprint.correctAnswer')}:</span>
      <span lang="ja"><Furigana text={correctText} /></span>
    </p>
  {/if}
  {#if explanation}
    <p class="explanation" lang={explanation.lang}><Furigana text={explanation.text} /></p>
  {/if}
  {#if question.reference}
    <p class="reference">
      <span class="muted">{i18n.t('sprint.reference')}:</span>
      {#if isLink}
        <a href={question.reference} target="_blank" rel="noopener noreferrer">{question.reference}</a>
      {:else}
        <Furigana text={question.reference} />
      {/if}
    </p>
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
    margin: var(--space-2) 0;
  }

  .verdict {
    font-weight: var(--font-weight-bold);
  }

  .explanation {
    white-space: pre-line;
  }

  .reference {
    overflow-wrap: anywhere;
  }

  .muted {
    color: var(--color-text-muted);
  }
</style>
