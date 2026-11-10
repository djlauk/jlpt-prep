<!-- Visible shortcut hint. Hidden from screen readers; buttons carry aria-keyshortcuts instead. -->
<script lang="ts">
  interface Props {
    key: string;
  }

  let { key }: Props = $props();
</script>

<kbd aria-hidden="true">{key}</kbd>

<style>
  kbd {
    display: inline-block;
    min-width: 1.6em;
    padding: 0 var(--space-1);
    border: var(--border-width) solid currentColor;
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
    font-size: 0.8em;
    font-weight: var(--font-weight-normal);
    line-height: 1.4;
    text-align: center;
    opacity: 0.75;
  }
</style>
