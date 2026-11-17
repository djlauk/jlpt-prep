<script lang="ts">
  import Field from './Field.svelte';

  interface Props {
    label: string;
    value: string;
    hint?: string | undefined;
    error?: string | undefined;
    /** Language of the content, e.g. "ja". */
    lang?: string | undefined;
    required?: boolean | undefined;
    disabled?: boolean | undefined;
    placeholder?: string | undefined;
  }

  let { label, value = $bindable(), hint, error, lang, required, disabled, placeholder }: Props = $props();
</script>

<Field {label} {hint} {error}>
  {#snippet children(id, describedby)}
    <input
      {id}
      class="control"
      type="text"
      bind:value
      {lang}
      {required}
      {disabled}
      {placeholder}
      aria-invalid={error ? true : undefined}
      aria-describedby={describedby}
    />
  {/snippet}
</Field>
