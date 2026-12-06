<!--
  One drill: verb, target form, answer field. The field keeps focus, so the
  number shortcuts of the other modes are off (SPEC section 13, typed
  answers): Enter checks and continues, Enter on an empty field means
  "I don't know", Esc ends the drill.
-->
<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Dialog from '../../lib/components/Dialog.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import Furigana from '../../lib/furigana/Furigana.svelte';
  import type { Drill } from '../../lib/conjugation/drill.svelte';
  import { FORMS } from '../../lib/conjugation/forms';
  import { convertAtCaret } from '../../lib/conjugation/romaji';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository } from '../../lib/repository';
  import { pickLanguage } from '../../lib/session/language';
  import AnswerReveal from './AnswerReveal.svelte';
  import { drillFlow } from './state.svelte';

  interface Props {
    drill: Drill;
  }

  let { drill }: Props = $props();

  const repository = getRepository();
  const id = $props.id();

  let value = $state('');
  let input = $state<HTMLInputElement>();
  let dialog = $state(false);

  const entry = $derived(drill.current);
  const answer = $derived(drill.currentAnswer);
  const form = $derived(entry ? FORMS.find((f) => f.key === entry.form) : undefined);
  const meaning = $derived(entry ? pickLanguage(entry.verb.meaning, i18n.locale, entry.language) : null);
  const total = $derived(drill.entries.length);

  // Back to the field after every change, so typing never needs the mouse.
  $effect(() => {
    void drill.index;
    void answer;
    if (!dialog) input?.focus();
  });

  function oninput(e: Event) {
    if ((e as InputEvent).isComposing || !input) return; // an IME is composing: leave its text alone
    const caret = input.selectionStart ?? value.length;
    const next = convertAtCaret(value, caret);
    if (next.value !== value) {
      value = next.value;
      input.value = next.value;
      input.setSelectionRange(next.caret, next.caret);
    }
  }

  function submit(text: string) {
    drill.submit(text);
    value = '';
    if (drill.feedback === 'end' && drill.current === null) void drillFlow.evaluate(repository);
  }

  function next() {
    if (!drill.next()) {
      void drillFlow.evaluate(repository);
      return;
    }
    value = '';
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.isComposing) return; // Enter confirms the IME's conversion
    if (e.key === 'Enter') {
      e.preventDefault();
      if (answer) next();
      else submit(value);
    } else if (e.key === 'Escape') {
      e.preventDefault();
      dialog = true;
    }
  }
</script>

{#if entry && form}
  <section class="run" aria-labelledby="{id}-title">
    <p class="progress" aria-live="polite">{i18n.t('conjugation.run.progress', { n: drill.index + 1, total })}</p>

    <div class="card">
      <h1 id="{id}-title" class="verb" lang="ja"><Furigana text={entry.verb.verb} /></h1>
      {#if meaning}
        <p class="meaning" lang={meaning.lang}>{meaning.text}</p>
      {/if}
      <p class="target">
        <span class="muted">{i18n.t('conjugation.run.target')}:</span>
        <strong>{i18n.t(`conjugation.form.${form.key}`)}</strong>
        <span lang="ja" class="pattern">{form.pattern}</span>
      </p>

      <label class="field" for="{id}-answer">
        <span>{i18n.t('conjugation.run.answer')}</span>
        <input
          bind:this={input}
          id="{id}-answer"
          type="text"
          lang="ja"
          autocomplete="off"
          autocapitalize="off"
          spellcheck="false"
          readonly={answer !== null}
          bind:value
          {oninput}
          {onkeydown}
          aria-describedby="{id}-hint"
        />
        <span id="{id}-hint" class="muted">{i18n.t('conjugation.run.inputHint')}</span>
      </label>

      {#if answer}
        <AnswerReveal {entry} {answer} />
      {/if}

      <div class="actions">
        {#if answer}
          <Button onclick={next} aria-keyshortcuts="Enter">
            {drill.index + 1 < total ? i18n.t('conjugation.run.next') : i18n.t('conjugation.run.finish')}
            <Kbd key="Enter" />
          </Button>
        {:else}
          <Button onclick={() => submit(value)} aria-keyshortcuts="Enter">
            {i18n.t('conjugation.run.check')}
            <Kbd key="Enter" />
          </Button>
          <Button variant="secondary" onclick={() => submit('')}>{i18n.t('sprint.unknown')}</Button>
        {/if}
        <Button variant="secondary" onclick={() => (dialog = true)} aria-keyshortcuts="Escape">
          {i18n.t('sprint.abort')}
          <Kbd key="Esc" />
        </Button>
      </div>
    </div>
  </section>
{/if}

<Dialog open={dialog} title={i18n.t('conjugation.abortDialog.title')} oncancel={() => (dialog = false)}>
  <p>{i18n.t('conjugation.abortDialog.body')}</p>
  {#snippet actions()}
    <Button
      onclick={() => {
        dialog = false;
        void drillFlow.evaluate(repository);
      }}>{i18n.t('sprint.abortDialog.evaluate')}</Button
    >
    <Button
      variant="secondary"
      onclick={() => {
        dialog = false;
        drillFlow.discard();
      }}>{i18n.t('sprint.abortDialog.discard')}</Button
    >
  {/snippet}
</Dialog>

<style>
  .progress {
    margin: 0 0 var(--space-2);
    color: var(--color-text-muted);
  }

  .card {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .verb {
    margin: 0;
    font-size: calc(var(--font-size-xl) * 1.5);
    font-weight: var(--font-weight-normal);
  }

  .meaning,
  .target {
    margin: 0;
  }

  .pattern {
    margin-left: var(--space-2);
  }

  .field {
    display: grid;
    gap: var(--space-1);
  }

  .field > span:first-child {
    font-weight: var(--font-weight-bold);
  }

  input {
    min-height: 3rem;
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
    font-size: var(--font-size-lg);
  }

  input[readonly] {
    color: var(--color-text-muted);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
