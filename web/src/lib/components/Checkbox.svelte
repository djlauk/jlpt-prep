<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    checked: boolean;
    onchange: (checked: boolean) => void;
    /** Label content. */
    children: Snippet;
    /** Optional hint below the label. */
    hint?: string;
  }

  let { checked, onchange, children, hint }: Props = $props();
  const id = $props.id();
</script>

<div class="checkbox">
  <input
    {id}
    type="checkbox"
    {checked}
    aria-describedby={hint ? `${id}-hint` : undefined}
    onchange={(e) => onchange(e.currentTarget.checked)}
  />
  <label for={id}>{@render children()}</label>
  {#if hint}
    <span id="{id}-hint" class="hint">{hint}</span>
  {/if}
</div>

<style>
  .checkbox {
    display: grid;
    grid-template-columns: auto 1fr;
    align-items: center;
    gap: var(--space-1) var(--space-2);
  }

  input {
    width: 1.125rem;
    height: 1.125rem;
    margin: 0;
    accent-color: var(--color-primary);
  }

  .hint {
    grid-column: 2;
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }
</style>
