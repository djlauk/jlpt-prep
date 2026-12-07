<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import Furigana from '../../lib/furigana/Furigana.svelte';
  import type { Drill } from '../../lib/conjugation/drill.svelte';
  import { variantText } from '../../lib/conjugation/conjugate';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository } from '../../lib/repository';
  import { drillFlow, type SaveState } from './state.svelte';

  interface Props {
    drill: Drill;
    save: SaveState;
  }

  let { drill, save }: Props = $props();

  const repository = getRepository();
  const counts = $derived(drill.counts());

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
  <h1>{i18n.t('conjugation.result.title')}</h1>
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
  <Button variant="secondary" onclick={() => void drillFlow.retrySave(repository)}>{i18n.t('home.retry')}</Button>
{/if}

<div class="actions">
  <button bind:this={againButton} type="button" class="again" onclick={() => drillFlow.restart()} disabled={save.kind === 'saving'}>
    {i18n.t('conjugation.result.again')}
    <Kbd key="Enter" />
  </button>
</div>

<section aria-labelledby="review-heading">
  <h2 id="review-heading">{i18n.t('result.review')}</h2>
  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          <th scope="col">{i18n.t('conjugation.result.word')}</th>
          <th scope="col">{i18n.t('conjugation.result.form')}</th>
          <th scope="col">{i18n.t('conjugation.yourAnswer')}</th>
          <th scope="col">{i18n.t('conjugation.answer')}</th>
          <th scope="col"><span class="visually-hidden">{i18n.t('conjugation.result.status')}</span></th>
        </tr>
      </thead>
      <tbody>
        {#each drill.entries as e, i (i)}
          {@const a = drill.answers[i] ?? null}
          {@const result = a?.result ?? 'unanswered'}
          <tr>
            <td lang="ja"><Furigana text={e.word.text} /></td>
            <td>{i18n.t(`conjugation.form.${e.form}`)}</td>
            <td lang="ja">{a?.typed ?? '–'}</td>
            <td lang="ja">
              {#each e.conjugation.variants as v, j (j)}
                {#if j > 0}・{/if}<Furigana text={variantText(v)} />
              {/each}
            </td>
            <td><span class={['badge', result]}>{i18n.t(`result.badge.${result}`)}</span></td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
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
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin: var(--space-4) 0;
    padding: 0;
    list-style: none;
  }

  .tile {
    display: grid;
    min-width: 7rem;
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--color-border);
    border-left-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-md);
    background: var(--color-surface);
  }

  .tile.correct {
    border-left-color: var(--color-success);
  }

  .tile.wrong,
  .tile.unknown {
    border-left-color: var(--color-danger);
  }

  .value {
    font-size: var(--font-size-xl);
    font-weight: var(--font-weight-bold);
  }

  .error {
    color: var(--color-danger);
  }

  .actions {
    margin: var(--space-4) 0 var(--space-6);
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

  .table-wrap {
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th,
  td {
    padding: var(--space-2) var(--space-3);
    border-bottom: var(--border-width) solid var(--color-border);
    text-align: left;
    vertical-align: top;
  }

  .badge {
    padding: 0 var(--space-2);
    border-radius: var(--radius-sm);
    font-size: var(--font-size-sm);
    white-space: nowrap;
  }

  .badge.correct {
    color: var(--color-success);
  }

  .badge.wrong,
  .badge.unknown {
    color: var(--color-danger);
  }

  .badge.unanswered {
    color: var(--color-text-muted);
  }

  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
</style>
