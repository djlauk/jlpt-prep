<!--
  Modal dialog on the native <dialog> element: the browser traps focus,
  makes the rest inert, and closes on Esc (reported via oncancel).
-->
<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    open: boolean;
    title: string;
    /** Esc or backdrop: the user backs out. */
    oncancel: () => void;
    children: Snippet;
    /** Buttons. The first one gets focus. */
    actions: Snippet;
  }

  let { open, title, oncancel, children, actions }: Props = $props();
  const id = $props.id();

  let dialog = $state<HTMLDialogElement>();

  $effect(() => {
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
      dialog.querySelector<HTMLElement>('.actions button')?.focus();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  });

  function handleCancel(e: Event) {
    e.preventDefault(); // the parent decides via open
    oncancel();
  }

  function handleClick(e: MouseEvent) {
    if (e.target === dialog) oncancel(); // click on the backdrop
  }
</script>

<dialog bind:this={dialog} aria-labelledby="{id}-title" oncancel={handleCancel} onclick={handleClick}>
  <div class="body">
    <h2 id="{id}-title">{title}</h2>
    {@render children()}
    <div class="actions">
      {@render actions()}
    </div>
  </div>
</dialog>

<style>
  dialog {
    max-width: min(32rem, calc(100vw - 2 * var(--space-4)));
    padding: 0;
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
    background: var(--color-surface);
    color: var(--color-text);
  }

  dialog::backdrop {
    background: var(--color-backdrop);
  }

  .body {
    padding: var(--space-4) var(--space-6);
  }

  h2 {
    margin-top: 0;
    font-size: var(--font-size-lg);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin-top: var(--space-4);
  }
</style>
