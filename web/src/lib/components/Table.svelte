<!-- A data table that scrolls sideways on narrow screens. -->
<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    /** Accessible name of the table. */
    label: string;
    /** <tr> with <th scope="col"> cells. */
    head: Snippet;
    /** <tr> rows. */
    children: Snippet;
  }

  let { label, head, children }: Props = $props();
</script>

<div class="wrap">
  <table aria-label={label}>
    <thead>{@render head()}</thead>
    <tbody>{@render children()}</tbody>
  </table>
</div>

<style>
  .wrap {
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--font-size-sm);
  }

  table :global(th),
  table :global(td) {
    padding: var(--space-2) var(--space-3);
    border-bottom: var(--border-width) solid var(--color-border);
    text-align: left;
    vertical-align: top;
  }

  table :global(th) {
    color: var(--color-text-muted);
    font-weight: var(--font-weight-bold);
    white-space: nowrap;
  }
</style>
