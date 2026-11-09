<script lang="ts" generics="T extends string">
  interface Option {
    value: T;
    label: string;
    lang?: string;
  }

  interface Props {
    label: string;
    value: T;
    options: readonly Option[];
    onchange: (value: T) => void;
  }

  let { label, value, options, onchange }: Props = $props();
  const id = $props.id();

  function handleChange(e: Event & { currentTarget: HTMLSelectElement }) {
    const picked = options.find((o) => o.value === e.currentTarget.value);
    if (picked) onchange(picked.value);
  }
</script>

<div class="field">
  <label for={id}>{label}</label>
  <select {id} {value} onchange={handleChange}>
    {#each options as option (option.value)}
      <option value={option.value} lang={option.lang}>{option.label}</option>
    {/each}
  </select>
</div>

<style>
  .field {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--font-size-sm);
  }

  label {
    color: var(--color-text-muted);
  }

  select {
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
  }
</style>
