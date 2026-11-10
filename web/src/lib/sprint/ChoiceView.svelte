<script lang="ts">
  import Kbd from '../components/Kbd.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { ChoiceQuestion } from '../repository';
  import type { Answer } from '../session/session.svelte';

  interface Props {
    question: ChoiceQuestion;
    /** Display order (1-based original indices). */
    order: number[];
    answer: Answer | null;
    editable: boolean;
    revealed: boolean;
    /** Display position, 1-based. */
    onchoose: (pos: number) => void;
  }

  let { question, order, answer, editable, revealed, onchoose }: Props = $props();

  const chosen = $derived(answer?.kind === 'choice' ? answer.option : null);
</script>

<ol class="options" aria-label={i18n.t('sprint.options')}>
  {#each order as option, i (option)}
    {@const isChosen = chosen === option}
    {@const isCorrect = question.answer === option}
    <li>
      <button
        type="button"
        data-answer
        class={['option', revealed && isCorrect && 'correct', revealed && isChosen && !isCorrect && 'wrong']}
        aria-pressed={isChosen}
        aria-keyshortcuts={String(i + 1)}
        aria-disabled={!editable}
        onclick={() => editable && onchoose(i + 1)}
      >
        <Kbd key={String(i + 1)} />
        <span class="label" lang="ja"><Furigana text={question.options[option - 1] ?? ''} /></span>
        {#if revealed && isCorrect}
          <span class="mark">✓<span class="visually-hidden">{i18n.t('sprint.correctAnswer')}</span></span>
        {:else if revealed && isChosen}
          <span class="mark">✗<span class="visually-hidden">{i18n.t('sprint.yourAnswer')}</span></span>
        {/if}
      </button>
    </li>
  {/each}
</ol>

<style>
  .options {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .option {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    min-height: 3rem;
    padding: var(--space-2) var(--space-4);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
    font-size: var(--font-size-lg);
    text-align: left;
    cursor: pointer;
  }

  .option:hover:not([aria-disabled='true']) {
    border-color: var(--color-text-muted);
  }

  .option[aria-pressed='true'] {
    border-color: var(--color-primary);
    box-shadow: inset 0 0 0 1px var(--color-primary);
  }

  .option[aria-disabled='true'] {
    cursor: default;
  }

  .option.correct {
    border-color: var(--color-success);
    box-shadow: inset 0 0 0 1px var(--color-success);
  }

  .option.wrong {
    border-color: var(--color-danger);
    box-shadow: inset 0 0 0 1px var(--color-danger);
  }

  .label {
    flex: 1;
  }

  .mark {
    font-weight: var(--font-weight-bold);
  }

  .correct .mark {
    color: var(--color-success);
  }

  .wrong .mark {
    color: var(--color-danger);
  }
</style>
