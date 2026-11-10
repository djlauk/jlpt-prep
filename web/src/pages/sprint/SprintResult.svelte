<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import Furigana from '../../lib/furigana/Furigana.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository } from '../../lib/repository';
  import type { Session } from '../../lib/session/session.svelte';
  import ChoiceView from '../../lib/sprint/ChoiceView.svelte';
  import Material from '../../lib/sprint/Material.svelte';
  import OrderingView from '../../lib/sprint/OrderingView.svelte';
  import Reveal from '../../lib/sprint/Reveal.svelte';
  import { sprint, type SaveState } from './state.svelte';

  interface Props {
    session: Session;
    save: SaveState;
  }

  let { session, save }: Props = $props();

  const repository = getRepository();
  const counts = $derived(session.counts());

  let againButton = $state<HTMLButtonElement>();
  $effect(() => {
    againButton?.focus();
  });

  const tiles = $derived([
    { key: 'correct', label: i18n.t('result.correct'), value: counts.correct },
    { key: 'wrong', label: i18n.t('result.wrong'), value: counts.wrong },
    { key: 'unknown', label: i18n.t('result.unknown'), value: counts.unknown },
  ] as const);
</script>

<section class="intro">
  <h1>{i18n.t('result.title')}</h1>
  <p class="summary">
    {i18n.t('result.summary', { correct: counts.correct, wrong: counts.wrong, unknown: counts.unknown })}
  </p>
</section>

<ul class="tiles">
  {#each tiles as t (t.key)}
    <li class={['tile', t.key]}>
      <span class="value">{t.value}</span>
      <span class="label">{t.label}</span>
    </li>
  {/each}
</ul>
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
  <Button variant="secondary" onclick={() => void sprint.retrySave(repository)}>{i18n.t('home.retry')}</Button>
{/if}

<div class="actions">
  <button bind:this={againButton} type="button" class="again" onclick={() => sprint.newSprint()} disabled={save.kind === 'saving'}>
    {i18n.t('result.again')}
    <Kbd key="Enter" />
  </button>
</div>

<section class="review" aria-labelledby="review-heading">
  <h2 id="review-heading">{i18n.t('result.review')}</h2>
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

  .tiles {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: var(--space-3);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .tile {
    display: grid;
    justify-items: center;
    padding: var(--space-4);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-top-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-lg);
  }

  .tile.correct {
    border-top-color: var(--color-success);
  }

  .tile.wrong,
  .tile.unknown {
    border-top-color: var(--color-danger);
  }

  .value {
    font-size: var(--font-size-xl);
    font-weight: var(--font-weight-bold);
  }

  .label {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .save {
    min-height: 1.5em;
  }

  .error {
    color: var(--color-danger);
  }

  .actions {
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

  .review ol {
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

  @media (max-width: 30rem) {
    .tiles {
      gap: var(--space-2);
    }
  }
</style>
