<script lang="ts">
  import Button from '../lib/components/Button.svelte';
  import Furigana from '../lib/furigana/Furigana.svelte';
  import { i18n } from '../lib/i18n/i18n.svelte';
  import { getRepository, SECTIONS, type Library, type LoadProblem, type SetSummary } from '../lib/repository';

  const repository = getRepository();

  type State =
    | { kind: 'loading' }
    | { kind: 'missing' }
    | { kind: 'error'; message: string }
    | { kind: 'ready'; library: Library };

  // Kept as data, not text, so the message follows a language switch.
  type Status =
    | { kind: 'none' }
    | { kind: 'reloaded'; sets: number; problems: number }
    | { kind: 'failed'; message: string };

  let current = $state<State>({ kind: 'loading' });
  let reloading = $state(false);
  let status = $state<Status>({ kind: 'none' });
  // Corrupt lines in progress/events.jsonl. null: could not be checked.
  let eventProblems = $state<LoadProblem[] | null>([]);

  const statusText = $derived.by(() => {
    switch (status.kind) {
      case 'none':
        return '';
      case 'reloaded':
        return i18n.t('library.reloaded', { sets: status.sets, problems: status.problems });
      case 'failed':
        return i18n.t('library.error', { message: status.message });
    }
  });

  const message = (err: unknown) => (err instanceof Error ? err.message : String(err));

  async function load() {
    current = { kind: 'loading' };
    status = { kind: 'none' };
    if (!(await repository.detectBackend())) {
      current = { kind: 'missing' };
      return;
    }
    try {
      const [library, log] = await Promise.all([
        repository.listSets(),
        repository.listEvents().catch(() => null),
      ]);
      current = { kind: 'ready', library };
      eventProblems = log ? log.problems : null;
    } catch (err) {
      current = { kind: 'error', message: message(err) };
    }
  }

  async function reload() {
    reloading = true;
    status = { kind: 'none' };
    try {
      const library = await repository.reload();
      current = { kind: 'ready', library };
      status = { kind: 'reloaded', sets: library.sets.length, problems: library.problems.length };
    } catch (err) {
      status = { kind: 'failed', message: message(err) };
    } finally {
      reloading = false;
    }
  }

  $effect(() => {
    void load();
  });

  function formatTime(iso: string): string {
    const d = new Date(iso);
    return Number.isNaN(d.getTime())
      ? iso
      : new Intl.DateTimeFormat(i18n.locale, { dateStyle: 'medium', timeStyle: 'medium' }).format(d);
  }

  function sectionCounts(set: SetSummary): string {
    return SECTIONS.filter((s) => set.sections[s])
      .map((s) => `${i18n.t(`section.${s}` as const)} ${set.sections[s]}`)
      .join(' · ');
  }
</script>

<section class="intro">
  <h1>{i18n.t('library.title')}</h1>
  <p>{i18n.t('library.intro')}</p>
  {#if current.kind === 'ready'}
    <div class="toolbar">
      <Button onclick={reload} disabled={reloading}>
        {reloading ? i18n.t('library.reloading') : i18n.t('library.reload')}
      </Button>
      <span class="muted">{i18n.t('library.loadedAt', { time: formatTime(current.library.loadedAt) })}</span>
    </div>
  {/if}
  <p class="status" role="status">{statusText}</p>
</section>

{#if current.kind === 'loading'}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else if current.kind === 'missing'}
  <p role="alert">{i18n.t('home.backend.missing')}</p>
  <Button variant="secondary" onclick={load}>{i18n.t('home.retry')}</Button>
{:else if current.kind === 'error'}
  <p role="alert">{i18n.t('library.error', { message: current.message })}</p>
  <Button variant="secondary" onclick={load}>{i18n.t('home.retry')}</Button>
{:else}
  {@const { sets, problems } = current.library}
  {#if problems.length > 0}
    <section class="card problems" aria-labelledby="problems-heading">
      <h2 id="problems-heading">{i18n.t('library.problems.heading', { count: problems.length })}</h2>
      <p>{i18n.t('library.problems.intro')}</p>
      <ul>
        {#each problems as p, i (i)}
          <li>
            <span class="where">
              <code>{p.file}</code>
              <span class="muted">
                {p.line > 0 ? i18n.t('library.problems.line', { line: p.line }) : i18n.t('library.problems.wholeFile')}
              </span>
            </span>
            <!-- Validator messages are English (they quote YAML field names). -->
            <span lang="en">{p.message}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  {#if eventProblems === null}
    <p class="card" role="alert">{i18n.t('library.events.unreadable')}</p>
  {:else if eventProblems.length > 0}
    <section class="card problems" aria-labelledby="event-problems-heading">
      <h2 id="event-problems-heading">{i18n.t('library.events.heading', { count: eventProblems.length })}</h2>
      <p>{i18n.t('library.events.intro')}</p>
      <ul>
        {#each eventProblems as p, i (i)}
          <li>
            <span class="where">
              <code>{p.file}</code>
              <span class="muted">{i18n.t('library.problems.line', { line: p.line })}</span>
            </span>
            <span lang="en">{p.message}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  <section class="card" aria-labelledby="sets-heading">
    <h2 id="sets-heading">{i18n.t('library.sets.heading', { count: sets.length })}</h2>
    {#if sets.length === 0}
      <p>{i18n.t('library.empty')}</p>
    {:else}
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th scope="col">{i18n.t('library.col.title')}</th>
              <th scope="col">{i18n.t('library.col.file')}</th>
              <th scope="col">{i18n.t('library.col.level')}</th>
              <th scope="col" class="num">{i18n.t('library.col.questions')}</th>
              <th scope="col" class="num">{i18n.t('library.col.groups')}</th>
              <th scope="col">{i18n.t('library.col.sections')}</th>
            </tr>
          </thead>
          <tbody>
            {#each sets as set (set.id)}
              <tr>
                <td><Furigana text={set.title} /></td>
                <td><code>{set.id}</code></td>
                <td>{set.level}</td>
                <td class="num">{set.questionCount}</td>
                <td class="num">{set.groupCount}</td>
                <td>{sectionCounts(set)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </section>
{/if}

<style>
  .intro h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .intro p {
    color: var(--color-text-muted);
  }

  .toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-4);
  }

  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .status {
    min-height: 1.5em;
    margin-bottom: 0;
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

  .problems {
    border-color: var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
  }

  .problems h2 {
    color: var(--color-danger);
  }

  .problems ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .problems li {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: var(--space-2) 0;
    border-top: var(--border-width) solid var(--color-border);
    overflow-wrap: anywhere;
  }

  .where {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    align-items: baseline;
  }

  code {
    font-family: var(--font-mono);
    font-size: var(--font-size-sm);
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

  th {
    color: var(--color-text-muted);
    font-weight: var(--font-weight-bold);
    font-size: var(--font-size-sm);
  }

  .num {
    text-align: right;
  }

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }
  }
</style>
