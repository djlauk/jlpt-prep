<!--
  Every question of a finished session, each expandable: material, the
  answer given, the correct answer, explanation, transcript.
-->
<script lang="ts">
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { Session } from '../session/session.svelte';
  import ChoiceView from './ChoiceView.svelte';
  import Material from './Material.svelte';
  import OrderingView from './OrderingView.svelte';
  import Reveal from './Reveal.svelte';

  interface Props {
    session: Session;
  }

  let { session }: Props = $props();
</script>

<ol>
  {#each session.items as it, i (i)}
    {@const r = session.result(it)}
    <li>
      <details>
        <summary>
          <span class={['badge', r]}>{i18n.t(`result.badge.${r}`)}</span>
          <span>{i + 1}.</span>
          {#if it.question.prompt}
            <span lang="ja" class="prompt"><Furigana text={it.question.prompt} /></span>
          {:else}
            <span class="muted">{i18n.t(`section.${it.question.section}`)}</span>
          {/if}
        </summary>
        <div class="detail">
          {#if it.group}
            <Material
              text={it.group.text}
              image={it.group.image}
              audio={it.group.audio}
              defaultLanguage={it.set.defaultLanguage}
              revealed
            />
          {/if}
          {#if it.question.image || it.question.audio}
            <Material image={it.question.image} audio={it.question.audio} defaultLanguage={it.set.defaultLanguage} revealed />
          {/if}
          {#if it.question.format === 'choice'}
            <ChoiceView question={it.question} order={it.order} answer={it.answer} editable={false} revealed onchoose={() => {}} />
          {:else}
            <OrderingView
              question={it.question}
              order={it.order}
              draft={it.answer?.kind === 'ordering' ? it.answer.tokens : []}
              editable={false}
              revealed
              correct={r === 'correct'}
              onpick={() => {}}
              onundo={() => {}}
            />
          {/if}
          <Reveal question={it.question} result={r} defaultLanguage={it.set.defaultLanguage} />
        </div>
      </details>
    </li>
  {/each}
</ol>

<style>
  ol {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  details {
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
  }

  summary {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-4);
    cursor: pointer;
  }

  .prompt {
    overflow-wrap: anywhere;
  }

  .badge {
    padding: 0 var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-bold);
  }

  .badge.correct {
    border-color: var(--color-success);
    color: var(--color-success);
  }

  .badge.wrong,
  .badge.unknown {
    border-color: var(--color-danger);
    color: var(--color-danger);
  }

  .badge.unanswered {
    color: var(--color-text-muted);
  }

  .detail {
    display: grid;
    gap: var(--space-4);
    padding: 0 var(--space-4) var(--space-4);
  }

  .muted {
    color: var(--color-text-muted);
  }
</style>
