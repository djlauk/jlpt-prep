<!--
  A collapsible section of the conjugation setup. The header shows the
  title and a one-line summary; an inactive section is dimmed.
-->
<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    title: string;
    summary: string;
    active?: boolean;
    open?: boolean;
    /** Without content the section is a plain header that doesn't open. */
    children?: Snippet;
  }

  let { title, summary, active = true, open = $bindable(false), children }: Props = $props();
</script>

{#if children}
  <details class={['section', !active && 'inactive']} bind:open>
    <summary>
      <span class="title">{title}</span>
      <span class="summary">{summary}</span>
    </summary>
    <div class="body">
      {@render children()}
    </div>
  </details>
{:else}
  <div class={['section', !active && 'inactive']}>
    <div class="head">
      <span class="title">{title}</span>
      <span class="summary">{summary}</span>
    </div>
  </div>
{/if}

<style>
  .section {
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  summary,
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-4);
    padding: var(--space-3) var(--space-4);
  }

  summary {
    list-style: none;
    cursor: pointer;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  /* Flex hides the native marker; draw one that turns when open. A header
     that doesn't open keeps the space, so the titles line up. */
  summary::before,
  .head::before {
    content: '▸';
    color: var(--color-text-muted);
    transition: transform 0.15s;
  }

  .head::before {
    visibility: hidden;
  }

  details[open] > summary::before {
    transform: rotate(90deg);
  }

  summary:focus-visible {
    outline: 2px solid var(--color-primary);
    outline-offset: 2px;
    border-radius: var(--radius-lg);
  }

  .title {
    font-weight: var(--font-weight-bold);
  }

  .summary {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .inactive summary,
  .inactive .head {
    opacity: 0.6;
  }

  .body {
    display: grid;
    gap: var(--space-4);
    padding: 0 var(--space-4) var(--space-4);
  }
</style>
