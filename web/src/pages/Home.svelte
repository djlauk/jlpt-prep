<script lang="ts">
  import Button from '../lib/components/Button.svelte';
  import { i18n } from '../lib/i18n/i18n.svelte';
  import { getRepository, type AppInfo } from '../lib/repository';
  import { routeHref } from '../lib/router/router.svelte';

  const repository = getRepository();

  type State =
    | { kind: 'loading' }
    | { kind: 'missing' }
    | { kind: 'error'; message: string }
    | { kind: 'ready'; info: AppInfo };

  let current = $state<State>({ kind: 'loading' });
  let problemCount = $state(0);

  async function load() {
    current = { kind: 'loading' };
    if (!(await repository.detectBackend())) {
      current = { kind: 'missing' };
      return;
    }
    try {
      current = { kind: 'ready', info: await repository.getInfo() };
      // The notice is a hint only; the library page shows load errors itself.
      problemCount = await repository.listSets().then(
        (lib) => lib.problems.length,
        () => 0,
      );
    } catch (err) {
      current = { kind: 'error', message: err instanceof Error ? err.message : String(err) };
    }
  }

  $effect(() => {
    void load();
  });
</script>

<section class="hero">
  <h1>{i18n.t('home.title')}</h1>
  <p>{i18n.t('home.intro')}</p>
  <p class="ctas">
    <a class="cta" href={routeHref('sprint')}>{i18n.t('home.startSprint')}</a>
    <a class="cta secondary" href={routeHref('conjugation')}>{i18n.t('home.startConjugation')}</a>
    <a class="cta secondary" href={routeHref('mini-exam')}>{i18n.t('home.startMiniExam')}</a>
    <a class="cta secondary" href={routeHref('full-exam')}>{i18n.t('home.startFullExam')}</a>
  </p>
</section>

{#if problemCount > 0}
  <p class="notice" role="alert">
    {i18n.t('home.problems')} <a href={routeHref('library')}>{i18n.t('home.problems.link')}</a>
  </p>
{/if}

<section class="card" aria-labelledby="info-heading" aria-busy={current.kind === 'loading'}>
  <h2 id="info-heading">{i18n.t('home.info.heading')}</h2>

  {#if current.kind === 'loading'}
    <p>{i18n.t('home.loading')}</p>
  {:else if current.kind === 'missing'}
    <p role="alert">{i18n.t('home.backend.missing')}</p>
    <Button variant="secondary" onclick={load}>{i18n.t('home.retry')}</Button>
  {:else if current.kind === 'error'}
    <p role="alert">{i18n.t('home.backend.error', { message: current.message })}</p>
    <Button variant="secondary" onclick={load}>{i18n.t('home.retry')}</Button>
  {:else}
    <dl>
      <dt>{i18n.t('home.info.version')}</dt>
      <dd>{current.info.version}</dd>
      <dt>{i18n.t('home.info.dataDir')}</dt>
      <dd><code>{current.info.dataDir}</code></dd>
      <dt>{i18n.t('home.info.mode')}</dt>
      <dd>{current.info.mode === 'server' ? i18n.t('home.info.mode.server') : current.info.mode}</dd>
    </dl>
  {/if}
</section>

<style>
  .hero h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .hero p {
    color: var(--color-text-muted);
  }

  .hero .cta {
    display: inline-flex;
    align-items: center;
    min-height: 2.75rem;
    padding: var(--space-2) var(--space-6);
    border-radius: var(--radius-md);
    background: var(--color-primary);
    color: var(--color-on-primary);
    font-weight: var(--font-weight-bold);
    text-decoration: none;
  }

  .hero .cta:hover {
    background: var(--color-primary-hover);
    color: var(--color-on-primary);
  }

  .ctas {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
  }

  .hero .cta.secondary {
    border: var(--border-width) solid var(--color-primary);
    background: transparent;
    color: var(--color-primary);
  }

  .hero .cta.secondary:hover {
    background: var(--color-surface);
    color: var(--color-primary);
  }

  .notice {
    margin-top: var(--space-6);
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
    border-radius: var(--radius-md);
    background: var(--color-surface);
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

  dl {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: var(--space-2) var(--space-4);
    margin: 0;
  }

  dt {
    color: var(--color-text-muted);
  }

  dd {
    margin: 0;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  code {
    font-family: var(--font-mono);
    font-size: var(--font-size-sm);
  }

  @media (max-width: 30rem) {
    .card {
      padding: var(--space-4);
    }

    dl {
      grid-template-columns: 1fr;
      gap: 0;
    }

    dd {
      margin-bottom: var(--space-2);
    }
  }
</style>
