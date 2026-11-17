<script lang="ts">
  import Field from './Field.svelte';

  interface Props {
    label: string;
    value: string;
    hint?: string | undefined;
    error?: string | undefined;
    lang?: string | undefined;
    rows?: number | undefined;
    disabled?: boolean | undefined;
  }

  let { label, value = $bindable(), hint, error, lang, rows = 3, disabled }: Props = $props();
</script>

<Field {label} {hint} {error}>
  {#snippet children(id, describedby)}
    <textarea
      {id}
      class="control"
      bind:value
      {lang}
      {rows}
      {disabled}
      aria-invalid={error ? true : undefined}
      aria-describedby={describedby}
    ></textarea>
  {/snippet}
</Field>
