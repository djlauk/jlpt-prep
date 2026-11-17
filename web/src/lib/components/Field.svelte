<!--
  Label, control, hint, and error stacked. The control gets the id and the
  describedby value from the snippet arguments.
-->
<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    label: string;
    hint?: string | undefined;
    error?: string | undefined;
    /** Renders the control: (id, describedby). */
    children: Snippet<[string, string | undefined]>;
  }

  let { label, hint, error, children }: Props = $props();
  const id = $props.id();
  const describedby = $derived(
    [hint ? `${id}-hint` : '', error ? `${id}-error` : ''].filter((s) => s !== '').join(' ') || undefined,
  );
</script>

<div class="field">
  <label for={id}>{label}</label>
  {@render children(id, describedby)}
  {#if hint}<span id="{id}-hint" class="hint">{hint}</span>{/if}
  {#if error}<span id="{id}-error" class="error">{error}</span>{/if}
</div>

<style>
  .field {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
  }

  label {
    font-weight: var(--font-weight-bold);
    font-size: var(--font-size-sm);
  }

  .hint {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .error {
    color: var(--color-danger);
    font-size: var(--font-size-sm);
  }
</style>
