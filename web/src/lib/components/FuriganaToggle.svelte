<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';

  interface Props {
    value: boolean;
    onchange: (value: boolean) => void;
  }

  let { value, onchange }: Props = $props();
</script>

<button type="button" class="toggle" aria-pressed={value} onclick={() => onchange(!value)}>
  <span class="sample" lang="ja" aria-hidden="true"><ruby>字<rt>じ</rt></ruby></span>
  {i18n.t('furigana.label')}
</button>

<style>
  .toggle {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-surface);
    color: var(--color-text-muted);
    font: inherit;
    font-size: var(--font-size-sm);
    cursor: pointer;
  }

  .toggle[aria-pressed='true'] {
    border-color: var(--color-primary);
    color: var(--color-text);
  }

  .toggle[aria-pressed='false'] rt {
    visibility: hidden;
  }

  .sample {
    line-height: 1;
  }
</style>
