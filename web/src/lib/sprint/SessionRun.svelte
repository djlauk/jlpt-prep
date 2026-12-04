<!--
  A running session (sprint, mini exam, full exam part): question,
  navigation, keyboard, abort and finish dialogs. The mode's SessionFlow ends
  it; a full exam part ends through onfinish instead.
-->
<script lang="ts">
  import { onMount, tick, type Snippet } from 'svelte';
  import type AudioPlayer from '../components/AudioPlayer.svelte';
  import Button from '../components/Button.svelte';
  import Dialog from '../components/Dialog.svelte';
  import Kbd from '../components/Kbd.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import { getRepository } from '../repository';
  import type { EventStore } from '../session/flow.svelte';
  import type { Session } from '../session/session.svelte';
  import ChoiceView from './ChoiceView.svelte';
  import { focusKind, keyAction, type KeyAction } from './keys';
  import Material from './Material.svelte';
  import OrderingView from './OrderingView.svelte';
  import Reveal from './Reveal.svelte';

  interface Flow {
    evaluate(store: EventStore): Promise<void>;
    discard(store: EventStore): Promise<void>;
  }

  interface Props {
    session: Session;
    flow: Flow;
    /** Extra content in the top bar (full exam: part and clock). */
    bar?: Snippet | undefined;
    /** Replaces evaluating at the end (full exam: ends the part). */
    onfinish?: (() => void) | undefined;
    /** Label of the finish button with onfinish. */
    finishLabel?: string | undefined;
  }

  let { session, flow, bar, onfinish, finishLabel }: Props = $props();

  const repository = getRepository();

  let dialog = $state<'none' | 'abort' | 'open'>('none');
  let questionEl = $state<HTMLElement>();
  let groupPlayer = $state<AudioPlayer>();
  let questionPlayer = $state<AudioPlayer>();

  const item = $derived(session.current);
  const total = $derived(session.items.length);
  // A full exam part only shows and visits its own items.
  const first = $derived(session.window?.from ?? 0);
  const last = $derived((session.window?.to ?? total) - 1);
  const isLast = $derived(session.index >= last);
  const visible = $derived(session.items.map((it, i) => ({ it, i })).filter(({ i }) => i >= first && i <= last));
  const revealed = $derived(item ? session.revealed(item) : false);
  const editable = $derived(item ? session.editable(item) : false);
  const result = $derived(item ? session.result(item) : 'unanswered');
  const needsConfirm = $derived(session.feedback === 'immediate' && item !== undefined && !item.locked);
  // Sessions across sections (mini exam) name the current section.
  const mixed = $derived(new Set(session.items.map((it) => it.question.section)).size > 1);
  const abortTexts = $derived(
    session.mode === 'full_exam'
      ? { title: i18n.t('fullExam.abortDialog.title'), body: i18n.t('fullExam.abortDialog.body') }
      : session.mode === 'mini_exam'
        ? { title: i18n.t('miniExam.abortDialog.title'), body: i18n.t('miniExam.abortDialog.body') }
        : { title: i18n.t('sprint.abortDialog.title'), body: i18n.t('sprint.abortDialog.body') },
  );
  // Open questions in this part (full exam) or the whole session.
  const openCount = $derived(visible.filter(({ it }) => !session.committed(it)).length);

  function done() {
    if (onfinish) onfinish();
    else void flow.evaluate(repository);
  }

  onMount(() => {
    session.resume();
    return () => session.suspend();
  });

  // Move focus to the question on every change, so screen readers read it
  // and Enter goes to the session, not a button clicked earlier.
  $effect(() => {
    void session.index;
    void tick().then(() => questionEl?.focus());
  });

  function primary() {
    if (!item) return;
    if (needsConfirm) {
      session.confirm();
      return;
    }
    if (isLast) finish();
    else session.next();
  }

  function finish() {
    if (openCount > 0) dialog = 'open';
    else done();
  }

  function player(): AudioPlayer | undefined {
    return questionPlayer ?? groupPlayer;
  }

  function run(action: KeyAction): boolean {
    if (!item) return false;
    switch (action.kind) {
      case 'pick':
        return item.question.format === 'choice' ? session.choose(action.n) : session.pickToken(action.n);
      case 'unknown':
        return session.unknown();
      case 'undo':
        return session.undoToken();
      case 'prev':
        return session.prev();
      case 'next':
        return session.next();
      case 'enter':
        primary();
        return true;
      case 'audioToggle':
        player()?.toggle();
        return player() !== undefined;
      case 'audioRestart':
        player()?.restart();
        return player() !== undefined;
      case 'abort':
        dialog = 'abort';
        return true;
    }
  }

  function onkeydown(e: KeyboardEvent) {
    if (dialog !== 'none' || e.defaultPrevented) return;
    const action = keyAction(e, focusKind(document.activeElement));
    if (action && run(action)) e.preventDefault();
    else if (action?.kind === 'undo' || action?.kind === 'audioToggle') e.preventDefault();
  }

  function stateLabel(i: number): string {
    const it = session.items[i];
    if (!it) return '';
    return session.committed(it) ? i18n.t('sprint.nav.answered') : i18n.t('sprint.nav.open');
  }
</script>

<svelte:window {onkeydown} />

{#if item}
  <div class="run">
    <header class="bar">
      <p class="progress" aria-live="polite">
        {#if mixed}<span class="section">{i18n.t(`section.${item.question.section}`)}</span>{/if}
        {i18n.t('sprint.progress', { current: session.index - first + 1, total: visible.length })}
      </p>
      {@render bar?.()}
      <Button variant="secondary" onclick={() => (dialog = 'abort')} aria-keyshortcuts="Escape">
        {i18n.t('sprint.abort')}
        <Kbd key="Esc" />
      </Button>
    </header>

    <nav class="steps" aria-label={i18n.t('sprint.nav.label')}>
      <ol>
        {#each visible as { it, i } (i)}
          <li>
            <button
              type="button"
              class={['step', session.committed(it) && 'done']}
              aria-current={i === session.index ? 'step' : undefined}
              aria-label={i18n.t('sprint.nav.item', { n: i - first + 1, state: stateLabel(i) })}
              onclick={() => session.goTo(i)}>{i - first + 1}</button
            >
          </li>
        {/each}
      </ol>
    </nav>

    <section class="question card" bind:this={questionEl} tabindex="-1" aria-label={i18n.t('sprint.progress', { current: session.index - first + 1, total: visible.length })}>
      {#if item.group}
        <div class="material">
          <Material
            text={item.group.text}
            image={item.group.image}
            audio={item.group.audio}
            defaultLanguage={item.set.defaultLanguage}
            {revealed}
            bind:player={groupPlayer}
            playsLeft={session.playsLeft(item.group.id)}
            onplaystart={() => session.startPlay(item.group?.id ?? '')}
          />
        </div>
      {/if}
      {#if item.question.image || item.question.audio}
        <div class="material">
          <Material
            image={item.question.image}
            audio={item.question.audio}
            defaultLanguage={item.set.defaultLanguage}
            {revealed}
            bind:player={questionPlayer}
            playsLeft={session.playsLeft(item.question.id)}
            onplaystart={() => session.startPlay(item.question.id)}
          />
        </div>
      {/if}

      {#if item.question.prompt}
        <p class="prompt" lang="ja"><Furigana text={item.question.prompt} /></p>
      {:else if item.question.format === 'ordering'}
        <p class="prompt">{i18n.t('sprint.ordering.defaultPrompt')}</p>
      {/if}

      {#if item.question.format === 'choice'}
        <ChoiceView
          question={item.question}
          order={item.order}
          answer={item.answer}
          {editable}
          {revealed}
          onchoose={(pos) => session.choose(pos)}
        />
      {:else}
        <OrderingView
          question={item.question}
          order={item.order}
          draft={item.answer?.kind === 'ordering' ? item.answer.tokens : item.draft}
          {editable}
          {revealed}
          correct={result === 'correct'}
          onpick={(pos) => session.pickToken(pos)}
          onundo={() => session.undoToken()}
        />
      {/if}

      {#if editable}
        <div class="unknown">
          <Button variant="secondary" data-answer onclick={() => session.unknown()} aria-keyshortcuts="0" aria-pressed={item.answer?.kind === 'unknown'}>
            {i18n.t('sprint.unknown')}
            <Kbd key="0" />
          </Button>
        </div>
      {/if}

      <div aria-live="polite">
        {#if revealed}
          <Reveal question={item.question} {result} defaultLanguage={item.set.defaultLanguage} />
        {/if}
      </div>
    </section>

    <div class="controls">
      <Button variant="secondary" onclick={() => session.prev()} disabled={session.index <= first} aria-keyshortcuts="ArrowLeft">
        <Kbd key="←" />
        {i18n.t('sprint.prev')}
      </Button>
      {#if !isLast}
        <Button variant="secondary" onclick={() => session.next()} aria-keyshortcuts="ArrowRight">
          {i18n.t('sprint.next')}
          <Kbd key="→" />
        </Button>
      {/if}
      <span class="spacer"></span>
      <Button onclick={primary} disabled={needsConfirm && !item.answer} aria-keyshortcuts="Enter">
        {needsConfirm ? i18n.t('sprint.check') : isLast ? (finishLabel ?? i18n.t('sprint.finish')) : i18n.t('sprint.continue')}
        <Kbd key="Enter" />
      </Button>
    </div>
    {#if !isLast}
      <p class="finish-early">
        <button type="button" class="link" onclick={finish}>{onfinish ? i18n.t('fullExam.endPartNow') : i18n.t('sprint.finishNow')}</button>
      </p>
    {/if}
  </div>
{/if}

<Dialog open={dialog === 'abort'} title={abortTexts.title} oncancel={() => (dialog = 'none')}>
  <p>{abortTexts.body}</p>
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (dialog = 'none')}>{i18n.t('sprint.keepGoing')}</Button>
    <Button
      onclick={() => {
        dialog = 'none';
        void flow.evaluate(repository);
      }}>{i18n.t('sprint.abortDialog.evaluate')}</Button
    >
    <Button
      variant="secondary"
      onclick={() => {
        dialog = 'none';
        void flow.discard(repository);
      }}>{i18n.t('sprint.abortDialog.discard')}</Button
    >
  {/snippet}
</Dialog>

<Dialog
  open={dialog === 'open'}
  title={i18n.t('sprint.openDialog.title', { count: openCount })}
  oncancel={() => (dialog = 'none')}
>
  <p>{onfinish ? i18n.t('fullExam.openDialog.body') : i18n.t('sprint.openDialog.body')}</p>
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (dialog = 'none')}>{i18n.t('sprint.keepGoing')}</Button>
    <Button
      onclick={() => {
        dialog = 'none';
        done();
      }}>{onfinish ? i18n.t('fullExam.openDialog.endPart') : i18n.t('sprint.openDialog.finish')}</Button
    >
  {/snippet}
</Dialog>

<style>
  .run {
    display: grid;
    gap: var(--space-4);
  }

  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
  }

  .progress {
    margin: 0;
    font-weight: var(--font-weight-bold);
  }

  .section {
    margin-right: var(--space-2);
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .steps ol {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .step {
    min-width: 2.25rem;
    min-height: 2.25rem;
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-surface);
    color: var(--color-text-muted);
    font: inherit;
    font-size: var(--font-size-sm);
    cursor: pointer;
  }

  .step.done {
    background: var(--color-bg);
    color: var(--color-text);
    border-color: var(--color-text-muted);
  }

  .step[aria-current='step'] {
    border-color: var(--color-primary);
    box-shadow: inset 0 0 0 1px var(--color-primary);
    color: var(--color-text);
    font-weight: var(--font-weight-bold);
  }

  .card {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .question:focus {
    outline: none;
  }

  .question:focus-visible {
    outline: var(--focus-width) solid var(--color-focus);
  }

  .material {
    display: grid;
    gap: var(--space-3);
    padding-bottom: var(--space-4);
    border-bottom: var(--border-width) solid var(--color-border);
  }

  .prompt {
    margin: 0;
    font-size: var(--font-size-lg);
    line-height: 2;
  }

  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
  }

  .spacer {
    flex: 1;
  }

  .finish-early {
    margin: 0;
    text-align: right;
  }

  .link {
    padding: 0;
    border: 0;
    background: none;
    color: var(--color-primary);
    font: inherit;
    font-size: var(--font-size-sm);
    text-decoration: underline;
    cursor: pointer;
  }

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
