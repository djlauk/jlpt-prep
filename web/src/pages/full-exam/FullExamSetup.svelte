<!--
  Full exam setup: pick an exam structure, see its parts, start. A saved
  running exam is offered to continue or evaluate first.
-->
<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import Kbd from '../../lib/components/Kbd.svelte';
  import Table from '../../lib/components/Table.svelte';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type Exam, type LangMap, type Section } from '../../lib/repository';
  import { ExamRun, examUnits, partSizes } from '../../lib/session/exam.svelte';
  import { assembleExam } from '../../lib/session/fullexam';
  import { pickLanguage } from '../../lib/session/language';
  import { loadPool, type Pool } from '../../lib/session/pool';
  import { defaultRng, newSessionId } from '../../lib/session/random';
  import { filterUnits, poolSize, seenCounts } from '../../lib/session/select';
  import { Session } from '../../lib/session/session.svelte';
  import { routeHref } from '../../lib/router/router.svelte';
  import { fullExam } from './state.svelte';

  const repository = getRepository();
  const id = $props.id();

  type Load =
    | { kind: 'loading' }
    | { kind: 'missing' }
    | { kind: 'error'; message: string }
    | ({ kind: 'ready'; exams: Exam[]; examProblems: number; draft: ExamRun | null } & Pool);

  let load = $state<Load>({ kind: 'loading' });
  let examId = $state(fullExam.flow.config?.examId ?? '');
  let startButton = $state<HTMLButtonElement>();
  let continueButton = $state<HTMLButtonElement>();

  async function fetchAll() {
    load = { kind: 'loading' };
    try {
      const pool = await loadPool(repository);
      if (!pool) {
        load = { kind: 'missing' };
        return;
      }
      const [list, draft] = await Promise.all([repository.listExams(), repository.getExamDraft()]);
      load = { kind: 'ready', ...pool, exams: list.exams, examProblems: list.problems.length, draft: ExamRun.restore(draft) };
    } catch (err) {
      load = { kind: 'error', message: err instanceof Error ? err.message : String(err) };
    }
  }

  $effect(() => {
    void fetchAll();
  });

  const exams = $derived(load.kind === 'ready' ? load.exams : []);
  const exam = $derived(exams.find((e) => e.id === examId));

  // An exam that no longer exists falls back to the first one.
  $effect(() => {
    if (!exams.some((e) => e.id === examId)) examId = exams[0]?.id ?? '';
  });

  function title(map: LangMap | undefined): string {
    return pickLanguage(map, i18n.locale, i18n.locale)?.text ?? '';
  }

  function available(section: Section): number {
    if (load.kind !== 'ready' || !exam) return 0;
    return poolSize(filterUnits(load.units, { section, level: exam.level }), 'questions');
  }

  const short = $derived(exam ? exam.parts.flatMap((p) => p.questions).filter((q) => available(q.section) < q.count) : []);
  // Every part needs questions; an empty part would only run down its clock.
  const emptyPart = $derived(exam?.parts.find((p) => p.questions.every((q) => available(q.section) === 0)));
  const totalMinutes = $derived(exam ? exam.parts.reduce((n, p) => n + p.minutes, 0) : 0);

  $effect(() => {
    if (load.kind !== 'ready') return;
    if (load.draft) continueButton?.focus();
    else startButton?.focus();
  });

  function start(e: SubmitEvent) {
    e.preventDefault();
    if (load.kind !== 'ready' || !exam || emptyPart) return;
    const draws = assembleExam(load.units, exam, seenCounts(load.events), defaultRng);
    const session = new Session({
      id: newSessionId(),
      mode: 'full_exam',
      feedback: 'end',
      units: examUnits(draws),
      rng: defaultRng,
      audioPlays: exam.audioPlays,
    });
    fullExam.start(ExamRun.start({ exam, session, partSizes: partSizes(draws) }), repository);
  }

  function resume(how: 'continue' | 'evaluate') {
    if (load.kind !== 'ready' || !load.draft) return;
    fullExam.start(load.draft, repository);
    if (how === 'evaluate' || load.draft.phase === 'done') void fullExam.evaluate(repository);
  }
</script>

<section class="intro">
  <h1>{i18n.t('fullExam.setup.title')}</h1>
  <p>{i18n.t('fullExam.setup.intro')}</p>
</section>

{#if load.kind === 'loading'}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else if load.kind === 'missing'}
  <p role="alert">{i18n.t('home.backend.missing')}</p>
  <Button variant="secondary" onclick={fetchAll}>{i18n.t('home.retry')}</Button>
{:else if load.kind === 'error'}
  <p role="alert">{i18n.t('sprint.setup.error', { message: load.message })}</p>
  <Button variant="secondary" onclick={fetchAll}>{i18n.t('home.retry')}</Button>
{:else if load.draft}
  <section class="card" aria-labelledby="{id}-draft">
    <h2 id="{id}-draft">{i18n.t('fullExam.draft.title')}</h2>
    <p>
      {i18n.t('fullExam.draft.body', {
        title: title(load.draft.exam.title),
        part: Math.min(load.draft.part + 1, load.draft.parts),
        total: load.draft.parts,
      })}
    </p>
    <div class="actions">
      <button bind:this={continueButton} type="button" class="start" onclick={() => resume('continue')}>
        {load.draft.phase === 'done' ? i18n.t('fullExam.draft.result') : i18n.t('fullExam.draft.continue')}
        <Kbd key="Enter" />
      </button>
      {#if load.draft.phase !== 'done'}
        <Button variant="secondary" onclick={() => resume('evaluate')}>{i18n.t('fullExam.draft.evaluate')}</Button>
      {/if}
    </div>
  </section>
{:else}
  {#if load.eventProblems.length > 0 || load.setProblems > 0 || load.examProblems > 0}
    <p class="notice" role="status">
      {load.eventProblems.length > 0 ? i18n.t('sprint.setup.eventProblems') : i18n.t('home.problems')}
      <a href={routeHref('library')}>{i18n.t('home.problems.link')}</a>
    </p>
  {/if}

  {#if !exam}
    <p role="status">{i18n.t('fullExam.setup.noExams')}</p>
  {:else}
    <form class="card" onsubmit={start}>
      {#if exams.length > 1}
        <div class="field">
          <label for="{id}-exam">{i18n.t('fullExam.setup.exam')}</label>
          <select id="{id}-exam" bind:value={examId}>
            {#each exams as e (e.id)}
              <option value={e.id}>{title(e.title)}</option>
            {/each}
          </select>
        </div>
      {:else}
        <h2>{title(exam.title)}</h2>
      {/if}

      <Table label={i18n.t('fullExam.setup.parts')}>
        {#snippet head()}
          <tr>
            <th scope="col">{i18n.t('fullExam.setup.part')}</th>
            <th scope="col">{i18n.t('fullExam.setup.questions')}</th>
            <th scope="col" class="num">{i18n.t('fullExam.setup.minutes')}</th>
          </tr>
        {/snippet}
        {#each exam.parts as p (p.id)}
          <tr>
            <th scope="row">{title(p.title)}</th>
            <td>
              {p.questions.map((q) => i18n.t('fullExam.setup.sectionCount', { section: i18n.t(`section.${q.section}`), count: q.count })).join(', ')}
            </td>
            <td class="num">{p.minutes}</td>
          </tr>
        {/each}
        <tr class="total">
          <th scope="row">{i18n.t('miniExam.result.total')}</th>
          <td></td>
          <td class="num">{totalMinutes}</td>
        </tr>
      </Table>

      <p class="muted">{i18n.t('fullExam.setup.rules', { level: exam.level, plays: exam.audioPlays })}</p>

      {#if emptyPart}
        <p role="status">{i18n.t('fullExam.setup.emptyPart', { title: title(emptyPart.title), level: exam.level })}</p>
      {:else if short.length > 0}
        <p role="status">
          {i18n.t('fullExam.setup.short', {
            sections: short.map((q) => i18n.t('fullExam.setup.sectionShort', { section: i18n.t(`section.${q.section}`), available: available(q.section), count: q.count })).join(', '),
          })}
        </p>
      {/if}

      <button bind:this={startButton} type="submit" class="start" disabled={emptyPart !== undefined}>
        {i18n.t('fullExam.setup.start')}
        <Kbd key="Enter" />
      </button>
    </form>
  {/if}
{/if}

<style>
  .intro h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .intro p,
  .muted {
    color: var(--color-text-muted);
  }

  .notice {
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-md);
    background: var(--color-surface);
  }

  .card {
    display: grid;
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

  .card p {
    margin: 0;
  }

  .field {
    display: grid;
    gap: var(--space-1);
    justify-items: start;
  }

  .field label {
    font-weight: var(--font-weight-bold);
  }

  select {
    min-height: 2.5rem;
    min-width: 8rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
  }

  .num {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }

  .total th,
  .total td {
    border-top: calc(var(--border-width) * 2) solid var(--color-border);
    font-weight: var(--font-weight-bold);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
  }

  .start {
    justify-self: start;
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

  .start:hover:not(:disabled) {
    background: var(--color-primary-hover);
  }

  .start:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  @media (max-width: 36rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
