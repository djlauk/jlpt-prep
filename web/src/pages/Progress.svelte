<!-- Progress: computed from raw events every time (SPEC §12). -->
<script lang="ts">
  import { saveFile } from '../lib/admin/download';
  import { serverMessage } from '../lib/admin/errors';
  import Button from '../lib/components/Button.svelte';
  import Dialog from '../lib/components/Dialog.svelte';
  import Select from '../lib/components/Select.svelte';
  import Table from '../lib/components/Table.svelte';
  import Furigana from '../lib/furigana/Furigana.svelte';
  import { i18n, message, type Message } from '../lib/i18n/i18n.svelte';
  import {
    getRepository,
    SECTIONS,
    type AnswerEvent,
    type ConjugationEvent,
    type FeedbackMode,
    type LoadProblem,
    type QuestionSet,
    type SessionMode,
    type VerbList,
    type AdjectiveList,
  } from '../lib/repository';
  import { routeHref } from '../lib/router/router.svelte';
  import { dateTime, percent, questionText } from '../lib/stats/format';
  import ConjugationCard from '../lib/stats/ConjugationCard.svelte';
  import SectionCard from '../lib/stats/SectionCard.svelte';
  import {
    chronological,
    filterEvents,
    filterOptions,
    indexQuestions,
    isCounted,
    orphanedAnswers,
    questionProgress,
    sectionStats,
    sessions,
    stateCounts,
    weakQuestions,
    weakTags,
    weeklyTrend,
  } from '../lib/stats/stats';

  interface Props {
    statsWindow: number;
  }

  let { statsWindow }: Props = $props();
  const repository = getRepository();

  type State =
    | { kind: 'loading' }
    | { kind: 'missing' }
    | { kind: 'error'; message: string }
    | {
        kind: 'ready';
        events: AnswerEvent[];
        conjugation: ConjugationEvent[];
        problems: LoadProblem[];
        sets: QuestionSet[];
        verbLists: VerbList[];
        adjectiveLists: AdjectiveList[];
      };

  let current = $state<State>({ kind: 'loading' });
  let mode = $state<SessionMode | 'all'>('all');
  let feedback = $state<FeedbackMode | 'all'>('all');
  let allSessions = $state(false);
  let confirmReset = $state(false);
  let busy = $state(false);
  let status = $state<Message | null>(null);

  async function load() {
    if (!(await repository.detectBackend())) {
      current = { kind: 'missing' };
      return;
    }
    try {
      const [library, log, verbs, adjectives] = await Promise.all([
        repository.listSets(),
        repository.listEvents(),
        repository.listVerbs(),
        repository.listAdjectives(),
      ]);
      const sets = await Promise.all(library.sets.map((s) => repository.getSet(s.id)));
      current = {
        kind: 'ready',
        events: chronological(log.events),
        conjugation: chronological(log.conjugation),
        problems: log.problems,
        sets,
        verbLists: verbs.lists,
        adjectiveLists: adjectives.lists,
      };
    } catch (err) {
      current = { kind: 'error', message: err instanceof Error ? err.message : String(err) };
    }
  }

  $effect(() => {
    void load();
  });

  const ready = $derived(current.kind === 'ready' ? current : null);
  const options = $derived(ready ? filterOptions(ready.events) : { modes: [], feedback: [] });
  const events = $derived(
    ready ? filterEvents(ready.events, { mode: mode === 'all' ? null : mode, feedback: feedback === 'all' ? null : feedback }) : [],
  );
  const known = $derived(ready ? indexQuestions(ready.sets) : new Map());
  const progress = $derived(questionProgress(events));
  const now = new Date();
  const sections = $derived(
    SECTIONS.map((s) => ({
      stats: sectionStats(events, s, statsWindow),
      states: stateCounts(known, progress, s),
      weeks: weeklyTrend(events, s, now),
    })),
  );
  const answered = $derived(events.some(isCounted));
  const orphans = $derived(orphanedAnswers(events, known));
  const tags = $derived(weakTags(events, known, statsWindow));
  const weak = $derived(weakQuestions(progress, known));
  const history = $derived(sessions(events));
  const shownHistory = $derived(allSessions ? history : history.slice(0, 10));

  const modeOptions = $derived([
    { value: 'all' as const, label: i18n.t('progress.filter.all') },
    ...options.modes.map((m) => ({ value: m, label: i18n.t(`progress.mode.${m}`) })),
  ]);
  const feedbackOptions = $derived([
    { value: 'all' as const, label: i18n.t('progress.filter.all') },
    ...options.feedback.map((f) => ({ value: f, label: i18n.t(`progress.feedback.${f}`) })),
  ]);

  const resultMark = { correct: '✓', wrong: '✗', unknown: '?' } as const;

  async function exportProgress() {
    status = null;
    try {
      saveFile(await repository.exportProgress());
    } catch (err) {
      status = message('progress.exportFailed', { message: serverMessage(err) });
    }
  }

  async function reset() {
    confirmReset = false;
    busy = true;
    status = null;
    try {
      const backup = await repository.resetProgress();
      status = backup ? message('progress.resetDone', { backup }) : message('progress.resetNothing');
      await load();
    } catch (err) {
      status = message('progress.resetFailed', { message: serverMessage(err) });
    } finally {
      busy = false;
    }
  }
</script>

<section class="intro">
  <h1>{i18n.t('progress.title')}</h1>
  <p>{i18n.t('progress.intro', { size: statsWindow })}</p>
  <p class="status" role="status">{status ? i18n.m(status) : ''}</p>
</section>

{#if current.kind === 'loading'}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else if current.kind === 'missing'}
  <p role="alert">{i18n.t('home.backend.missing')}</p>
  <Button variant="secondary" onclick={load}>{i18n.t('home.retry')}</Button>
{:else if current.kind === 'error'}
  <p role="alert">{i18n.t('progress.error', { message: current.message })}</p>
  <Button variant="secondary" onclick={load}>{i18n.t('home.retry')}</Button>
{:else}
  {#if current.problems.length > 0}
    <p class="card notice">
      {i18n.t('progress.corrupt', { count: current.problems.length })}
      <a href={routeHref('library')}>{i18n.t('progress.corruptLink')}</a>
    </p>
  {/if}

  {#if options.modes.length > 1 || options.feedback.length > 1}
    <div class="filters">
      {#if options.modes.length > 1}
        <Select label={i18n.t('progress.filter.mode')} value={mode} options={modeOptions} onchange={(v) => (mode = v)} />
      {/if}
      {#if options.feedback.length > 1}
        <Select label={i18n.t('progress.filter.feedback')} value={feedback} options={feedbackOptions} onchange={(v) => (feedback = v)} />
      {/if}
    </div>
  {/if}

  {#if !answered}
    <p class="card">{i18n.t('progress.empty')} <a href={routeHref('sprint')}>{i18n.t('progress.startSprint')}</a></p>
  {:else}
    <div class="sections">
      {#each sections as s (s.stats.section)}
        <SectionCard stats={s.stats} states={s.states} weeks={s.weeks} windowSize={statsWindow} />
      {/each}
    </div>
    {#if orphans > 0}
      <p class="muted">{i18n.t('progress.orphans', { count: orphans })}</p>
    {/if}

    <section class="card" aria-labelledby="weak-tags">
      <h2 id="weak-tags">{i18n.t('progress.tags.heading')}</h2>
      {#if tags.length === 0}
        <p class="muted">{i18n.t('progress.tags.none')}</p>
      {:else}
        <ul class="plain">
          {#each tags as t (t.tag)}
            <li><code>{t.tag}</code> {percent(t.window)} <span class="muted">{i18n.t('progress.answers', { count: t.window.total })}</span></li>
          {/each}
        </ul>
      {/if}
    </section>

    <section class="card" aria-labelledby="weak-questions">
      <h2 id="weak-questions">{i18n.t('progress.weak.heading')}</h2>
      <p class="muted">{i18n.t('progress.weak.intro')}</p>
      {#if weak.length === 0}
        <p>{i18n.t('progress.weak.none')}</p>
      {:else}
        <ul class="plain weak">
          {#each weak as w (w.question.id)}
            {@const q = w.question}
            {@const c = w.progress.confusedWith}
            <li>
              <a href={routeHref('library', w.set.id, q.id)} lang="ja"><Furigana text={questionText(q)} /></a>
              <span class="muted">{i18n.t(`section.${q.section}`)} · {w.set.title} · {i18n.t(`progress.state.${w.progress.state}`)}</span>
              <span class="dots" aria-label={i18n.t('progress.weak.recent', { results: w.progress.recent.map((r) => i18n.t(`progress.result.${r}`)).join(', ') })}>
                {#each w.progress.recent as r, i (i)}<span class="dot {r}" aria-hidden="true">{resultMark[r]}</span>{/each}
              </span>
              {#if c && q.format === 'choice' && q.options[c.option - 1] !== undefined}
                <span class="muted">
                  {i18n.t('progress.weak.confused', { count: c.count })}
                  <span lang="ja"><Furigana text={q.options[c.option - 1] ?? ''} /></span>
                </span>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </section>

    <section class="card" aria-labelledby="history">
      <h2 id="history">{i18n.t('progress.history.heading')}</h2>
      <Table label={i18n.t('progress.history.heading')}>
        {#snippet head()}
          <tr>
            <th scope="col">{i18n.t('progress.history.when')}</th>
            <th scope="col">{i18n.t('progress.history.mode')}</th>
            <th scope="col">{i18n.t('progress.history.sections')}</th>
            <th scope="col">{i18n.t('progress.history.result')}</th>
          </tr>
        {/snippet}
        {#each shownHistory as s (s.session)}
          <tr>
            <td>{dateTime(s.ts)}</td>
            <td>{i18n.t(`progress.mode.${s.mode}`)} · {i18n.t(`progress.feedback.${s.feedback}`)}</td>
            <td>{s.sections.map((x) => i18n.t(`section.${x}`)).join(', ')}</td>
            <td>
              {i18n.t('progress.tally', { correct: s.tally.correct, wrong: s.tally.wrong, unknown: s.tally.unknown })}
              {#if s.unanswered > 0}<span class="muted">{i18n.t('progress.history.open', { count: s.unanswered })}</span>{/if}
            </td>
          </tr>
        {/each}
      </Table>
      {#if history.length > 10}
        <Button variant="secondary" onclick={() => (allSessions = !allSessions)}>
          {allSessions ? i18n.t('progress.history.fewer') : i18n.t('progress.history.all', { count: history.length })}
        </Button>
      {/if}
    </section>
  {/if}

  {#if current.conjugation.some((e) => e.result !== 'unanswered')}
    <ConjugationCard events={current.conjugation} verbLists={current.verbLists} adjectiveLists={current.adjectiveLists} {statsWindow} />
  {/if}

  <section class="card" aria-labelledby="data">
    <h2 id="data">{i18n.t('progress.data.heading')}</h2>
    <p class="muted">{i18n.t('progress.data.intro')}</p>
    <div class="toolbar">
      <Button variant="secondary" onclick={exportProgress}>{i18n.t('progress.export')}</Button>
      <Button variant="secondary" disabled={busy || current.events.length + current.conjugation.length === 0} onclick={() => (confirmReset = true)}>{i18n.t('progress.reset')}</Button>
    </div>
  </section>
{/if}

<Dialog open={confirmReset} title={i18n.t('progress.resetTitle')} oncancel={() => (confirmReset = false)}>
  <p>{i18n.t('progress.resetText')}</p>
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (confirmReset = false)}>{i18n.t('admin.cancel')}</Button>
    <Button onclick={reset}>{i18n.t('progress.resetConfirm')}</Button>
  {/snippet}
</Dialog>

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

  .status {
    min-height: 1.5em;
    margin-bottom: 0;
  }

  .filters {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-4);
    margin-bottom: var(--space-4);
  }

  .sections {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr));
    gap: var(--space-4);
  }

  .card {
    margin-top: var(--space-6);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .card h2 {
    margin-top: 0;
    font-size: var(--font-size-lg);
  }

  .notice {
    border-left: calc(var(--border-width) * 4) solid var(--color-danger);
  }

  .plain {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .plain li {
    padding: var(--space-1) 0;
  }

  .weak li {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-3);
    border-bottom: var(--border-width) solid var(--color-border);
  }

  .dots {
    display: inline-flex;
    gap: 2px;
  }

  .dot {
    display: inline-grid;
    place-items: center;
    width: 1.25rem;
    height: 1.25rem;
    border-radius: 50%;
    font-size: var(--font-size-sm);
    color: var(--color-on-primary);
  }

  .dot.correct {
    background: var(--color-success);
  }

  .dot.wrong {
    background: var(--color-danger);
  }

  .dot.unknown {
    background: var(--color-text-muted);
  }

  .toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
  }
</style>
