<!-- A button that opens the file picker. The native input stays hidden. -->
<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    /** Accepted types, e.g. "image/*,.svg". */
    accept?: string | undefined;
    disabled?: boolean | undefined;
    onpick: (file: File) => void;
    children: Snippet;
  }

  let { accept, disabled, onpick, children }: Props = $props();
  let input = $state<HTMLInputElement>();

  function handleChange(e: Event & { currentTarget: HTMLInputElement }) {
    const file = e.currentTarget.files?.[0];
    e.currentTarget.value = ''; // picking the same file again fires change again
    if (file) onpick(file);
  }
</script>

<input bind:this={input} type="file" class="visually-hidden" tabindex="-1" aria-hidden="true" {accept} onchange={handleChange} />
<button type="button" class="pick" {disabled} onclick={() => input?.click()}>{@render children()}</button>

<style>
  .pick {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
    cursor: pointer;
  }

  .pick:hover:not(:disabled) {
    border-color: var(--color-text-muted);
  }

  .pick:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
