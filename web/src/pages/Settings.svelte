<script lang="ts">
  import { untrack } from 'svelte';
  import Button from '../lib/components/Button.svelte';
  import Checkbox from '../lib/components/Checkbox.svelte';
  import LanguageSwitcher from '../lib/components/LanguageSwitcher.svelte';
  import ThemeSwitcher from '../lib/components/ThemeSwitcher.svelte';
  import { i18n } from '../lib/i18n/i18n.svelte';
  import type { LoadProblem, MiniExamSetup, Settings } from '../lib/repository';
  import {
    AUDIO_PLAYS_MAX,
    AUDIO_PLAYS_MIN,
    isAudioPlays,
    isMiniExamSetup,
    isSprintCount,
    isStatsWindow,
    SPRINT_COUNT_MAX,
    SPRINT_COUNT_MIN,
    STATS_WINDOW_MAX,
    STATS_WINDOW_MIN,
  } from '../lib/repository/settings-store';
  import CompositionEditor from './mini-exam/CompositionEditor.svelte';

  interface Props {
    settings: Settings;
    /** Problems of settings.yaml. Non-empty: affected fields use defaults. */
    problems: LoadProblem[];
    /** Why the last save failed. */
    saveError: 'none' | 'broken' | 'failed';
    onchange: (patch: Partial<Settings>) => void;
    /** Replaces a settings.yaml that has problems with the current settings. */
    onoverwrite: () => void;
  }

  let { settings, problems, saveError, onchange, onoverwrite }: Props = $props();
  const id = $props.id();

  // Draft of the number field: applied only while valid, so typing "2" on
  // the way to "25" does not stop at an intermediate value for long.
  // Follows outside changes (for example the sprint setup page).
  let count = $derived<number>(settings.sprintCount);
  const countOk = $derived(isSprintCount(count));

  function applyCount() {
    if (countOk && count !== settings.sprintCount) onchange({ sprintCount: count });
  }

  let windowSize = $derived<number>(settings.statsWindow);
  const windowOk = $derived(isStatsWindow(windowSize));

  function applyWindow() {
    if (windowOk && windowSize !== settings.statsWindow) onchange({ statsWindow: windowSize });
  }

  let plays = $derived<number>(settings.audioPlays);
  const playsOk = $derived(isAudioPlays(plays));

  function applyPlays() {
    if (playsOk && plays !== settings.audioPlays) onchange({ audioPlays: plays });
  }

  // Draft of the composition: saved while valid, follows outside changes
  // (the mini exam setup saves what it starts with).
  const sameExam = (a: MiniExamSetup, b: MiniExamSetup) => JSON.stringify(a) === JSON.stringify(b);
  // svelte-ignore state_referenced_locally
  let exam = $state<MiniExamSetup>({ ...settings.miniExam, order: [...settings.miniExam.order] });

  $effect(() => {
    const outside = settings.miniExam;
    untrack(() => {
      if (!sameExam(outside, $state.snapshot(exam))) exam = { ...outside, order: [...outside.order] };
    });
  });

  $effect(() => {
    const draft = $state.snapshot(exam);
    if (isMiniExamSetup(draft) && !sameExam(draft, untrack(() => settings.miniExam))) onchange({ miniExam: draft });
  });
</script>

<section class="intro">
  <h1>{i18n.t('settings.title')}</h1>
  <p>{i18n.t('settings.intro')}</p>
</section>

{#if problems.length > 0}
  <section class="card notice" aria-labelledby="{id}-problems">
    <h2 id="{id}-problems">{i18n.t('settings.problems.heading')}</h2>
    <p>{i18n.t('settings.problems.intro')}</p>
    <ul>
      {#each problems as p, i (i)}
        <li><code>{p.line > 0 ? `${p.file}:${p.line}` : p.file}</code> {p.message}</li>
      {/each}
    </ul>
    {#if saveError === 'broken'}
      <p role="alert">{i18n.t('settings.problems.notSaved')}</p>
    {/if}
    <div>
      <Button onclick={onoverwrite}>{i18n.t('settings.problems.overwrite')}</Button>
    </div>
  </section>
{/if}

{#if saveError === 'failed'}
  <p class="card notice" role="alert">{i18n.t('settings.saveFailed')}</p>
{/if}

<section class="card" aria-labelledby="{id}-display">
  <h2 id="{id}-display">{i18n.t('settings.display.heading')}</h2>
  <LanguageSwitcher value={settings.language} onchange={(language) => onchange({ language })} />
  <ThemeSwitcher value={settings.theme} onchange={(theme) => onchange({ theme })} />
  <Checkbox
    checked={settings.furigana}
    onchange={(furigana) => onchange({ furigana })}
    hint={i18n.t('settings.furigana.hint')}
  >
    {i18n.t('settings.furigana.label')}
  </Checkbox>
</section>

<section class="card" aria-labelledby="{id}-sprint">
  <h2 id="{id}-sprint">{i18n.t('settings.sprint.heading')}</h2>
  <div class="field">
    <label for="{id}-count">{i18n.t('settings.sprint.count')}</label>
    <input
      id="{id}-count"
      type="number"
      min={SPRINT_COUNT_MIN}
      max={SPRINT_COUNT_MAX}
      step="1"
      bind:value={count}
      oninput={applyCount}
      aria-invalid={!countOk}
      aria-describedby="{id}-count-hint"
    />
    <span id="{id}-count-hint" class="muted">
      {i18n.t('sprint.setup.countHint', { min: SPRINT_COUNT_MIN, max: SPRINT_COUNT_MAX })}
    </span>
  </div>
</section>

<section class="card" aria-labelledby="{id}-exam">
  <h2 id="{id}-exam">{i18n.t('settings.miniExam.heading')}</h2>
  <p class="muted">{i18n.t('settings.miniExam.intro')}</p>
  <CompositionEditor bind:value={exam} />
  <div class="field">
    <label for="{id}-plays">{i18n.t('settings.miniExam.plays')}</label>
    <input
      id="{id}-plays"
      type="number"
      min={AUDIO_PLAYS_MIN}
      max={AUDIO_PLAYS_MAX}
      step="1"
      bind:value={plays}
      oninput={applyPlays}
      aria-invalid={!playsOk}
      aria-describedby="{id}-plays-hint"
    />
    <span id="{id}-plays-hint" class="muted">
      {i18n.t('settings.miniExam.playsHint', { min: AUDIO_PLAYS_MIN, max: AUDIO_PLAYS_MAX })}
    </span>
  </div>
</section>

<section class="card" aria-labelledby="{id}-progress">
  <h2 id="{id}-progress">{i18n.t('settings.progress.heading')}</h2>
  <div class="field">
    <label for="{id}-window">{i18n.t('settings.progress.window')}</label>
    <input
      id="{id}-window"
      type="number"
      min={STATS_WINDOW_MIN}
      max={STATS_WINDOW_MAX}
      step="1"
      bind:value={windowSize}
      oninput={applyWindow}
      aria-invalid={!windowOk}
      aria-describedby="{id}-window-hint"
    />
    <span id="{id}-window-hint" class="muted">
      {i18n.t('settings.progress.windowHint', { min: STATS_WINDOW_MIN, max: STATS_WINDOW_MAX })}
    </span>
  </div>
</section>

<style>
  .intro h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .intro p,
  .muted {
    color: var(--color-text-muted);
  }

  .muted {
    font-size: var(--font-size-sm);
  }

  .card {
    display: grid;
    justify-items: start;
    gap: var(--space-4);
    margin-top: var(--space-6);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .card h2 {
    margin: 0;
    font-size: var(--font-size-lg);
  }

  .notice {
    border-color: var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
  }

  .notice ul,
  .notice p {
    margin: 0;
  }

  .field {
    display: grid;
    gap: var(--space-1);
  }

  input[type='number'] {
    width: 6rem;
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
  }

  input[aria-invalid='true'] {
    border-color: var(--color-danger);
  }
</style>
