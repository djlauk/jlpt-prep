<script lang="ts">
  import type { Snippet } from 'svelte';
  import { i18n, type MessageKey } from '../i18n/i18n.svelte';
  import { routeHref, type Route } from '../router/router.svelte';

  interface Props {
    /** Current page, marked in the navigation. */
    route: Route;
    /** Controls shown in the header (theme, language). */
    actions: Snippet;
    children: Snippet;
  }

  let { route, actions, children }: Props = $props();

  const nav: { route: Route; label: MessageKey }[] = [
    { route: 'home', label: 'nav.home' },
    { route: 'sprint', label: 'nav.sprint' },
    { route: 'conjugation', label: 'nav.conjugation' },
    { route: 'mini-exam', label: 'nav.miniExam' },
    { route: 'full-exam', label: 'nav.fullExam' },
    { route: 'progress', label: 'nav.progress' },
    { route: 'library', label: 'nav.library' },
    { route: 'settings', label: 'nav.settings' },
  ];
</script>

<a class="skip-link" href="#main">{i18n.t('app.skipToContent')}</a>

<header class="header">
  <div class="header-inner">
    <a class="brand" href="#/">{i18n.t('app.title')}</a>
    <nav aria-label={i18n.t('nav.label')}>
      <ul>
        {#each nav as item (item.route)}
          <li>
            <a href={routeHref(item.route)} aria-current={item.route === route ? 'page' : undefined}>{i18n.t(item.label)}</a>
          </li>
        {/each}
      </ul>
    </nav>
    <div class="actions">
      {@render actions()}
    </div>
  </div>
</header>

<main id="main" tabindex="-1">
  {@render children()}
</main>

<style>
  .skip-link {
    position: absolute;
    left: var(--space-2);
    top: -10rem;
    padding: var(--space-2) var(--space-4);
    background: var(--color-surface);
    border-radius: var(--radius-sm);
    z-index: 10;
  }

  .skip-link:focus {
    top: var(--space-2);
  }

  .header {
    background: var(--color-surface);
    border-bottom: var(--border-width) solid var(--color-border);
  }

  .header-inner {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-6);
    max-width: var(--content-max-width);
    margin: 0 auto;
    padding: var(--space-3) var(--space-4);
  }

  .brand {
    font-size: var(--font-size-lg);
    font-weight: var(--font-weight-bold);
    color: var(--color-text);
    text-decoration: none;
  }

  nav ul {
    display: flex;
    gap: var(--space-4);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  nav a {
    color: var(--color-text-muted);
    text-decoration: none;
  }

  nav a[aria-current='page'] {
    color: var(--color-text);
    text-decoration: underline;
    text-underline-offset: 0.3em;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin-left: auto;
  }

  main {
    max-width: var(--content-max-width);
    margin: 0 auto;
    padding: var(--space-6) var(--space-4);
  }

  main:focus {
    outline: none;
  }

  @media (max-width: 30rem) {
    .actions {
      margin-left: 0;
      width: 100%;
    }
  }
</style>
