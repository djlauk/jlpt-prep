<script lang="ts">
  import Button from '../components/Button.svelte';
  import Kbd from '../components/Kbd.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { OrderingQuestion } from '../repository';

  interface Props {
    question: OrderingQuestion;
    /** Display order of the token pool (1-based original indices). */
    order: number[];
    /** Placed tokens (original indices). */
    draft: number[];
    editable: boolean;
    revealed: boolean;
    correct: boolean;
    /** Display position, 1-based. */
    onpick: (pos: number) => void;
    onundo: () => void;
  }

  let { question, order, draft, editable, revealed, correct, onpick, onundo }: Props = $props();

  const token = (i: number) => question.tokens[i - 1] ?? '';
  const blanks = $derived(Math.max(0, question.tokens.length - draft.length));
</script>

<p class="visually-hidden" aria-live="polite">
  {i18n.t('sprint.ordering.placed', { placed: draft.length, total: question.tokens.length })}
</p>
<div class={['sentence', revealed && (correct ? 'correct' : 'wrong')]} lang="ja">
  {#if question.before}<span><Furigana text={question.before} /></span>{/if}
  {#each draft as t (t)}
    <span class="placed"><Furigana text={token(t)} /></span>
  {/each}
  {#each { length: blanks }, i (i)}
    <span class="blank" aria-hidden="true"></span>
  {/each}
  {#if question.after}<span><Furigana text={question.after} /></span>{/if}
</div>

<div class="pool" role="group" aria-label={i18n.t('sprint.ordering.pool')}>
  {#each order as t, i (t)}
    {@const used = draft.includes(t)}
    <button
      type="button"
      data-answer
      class="token"
      aria-keyshortcuts={String(i + 1)}
      aria-disabled={!editable || used}
      onclick={() => editable && !used && onpick(i + 1)}
    >
      <Kbd key={String(i + 1)} />
      <span lang="ja"><Furigana text={token(t)} /></span>
    </button>
  {/each}
</div>

{#if editable}
  <div class="undo">
    <Button variant="secondary" onclick={onundo} disabled={draft.length === 0} aria-keyshortcuts="Backspace">
      {i18n.t('sprint.ordering.undo')}
      <Kbd key="⌫" />
    </Button>
  </div>
{/if}

<style>
  .sentence {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-height: 3.5rem;
    padding: var(--space-3);
    border: var(--border-width) dashed var(--color-border);
    border-radius: var(--radius-md);
    font-size: var(--font-size-lg);
  }

  .sentence.correct {
    border: var(--border-width) solid var(--color-success);
  }

  .sentence.wrong {
    border: var(--border-width) solid var(--color-danger);
  }

  .placed {
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
  }

  .blank {
    display: inline-block;
    width: 3em;
    height: 1.5em;
    border-bottom: var(--border-width) solid var(--color-text-muted);
  }

  .pool {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }

  .token {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 3rem;
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
    font-size: var(--font-size-lg);
    cursor: pointer;
  }

  .token[aria-disabled='true'] {
    opacity: 0.4;
    cursor: default;
  }

  .undo {
    margin-top: var(--space-3);
  }
</style>
