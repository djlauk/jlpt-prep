<!--
  Mini exam composition: a count per section and the section order (up and
  down buttons), plus "Reset to standard". With available, each row shows
  how much material there is.
-->
<script lang="ts">
  import Button from '../../lib/components/Button.svelte';
  import { i18n, type MessageKey } from '../../lib/i18n/i18n.svelte';
  import type { MiniExamSetup, Section } from '../../lib/repository';
  import { isMiniExamCount, MINI_EXAM_LIMITS, standardMiniExam } from '../../lib/repository/settings-store';

  interface Props {
    value: MiniExamSetup;
    /** Material per section in its measure; missing: not shown. */
    available?: ((s: Section) => number) | undefined;
  }

  let { value = $bindable(), available }: Props = $props();
  const id = $props.id();

  const unitLabel: Record<Section, MessageKey> = {
    vocabulary: 'miniExam.setup.unit.questions',
    grammar: 'miniExam.setup.unit.questions',
    reading: 'miniExam.setup.unit.passages',
    listening: 'miniExam.setup.unit.pieces',
  };

  const isStandard = $derived(JSON.stringify(value) === JSON.stringify(standardMiniExam()));

  function move(index: number, delta: -1 | 1) {
    const order = [...value.order];
    const a = order[index];
    const b = order[index + delta];
    if (a === undefined || b === undefined) return;
    order[index] = b;
    order[index + delta] = a;
    value.order = order;
  }

  function reset() {
    value = standardMiniExam();
  }
</script>

<fieldset>
  <legend>{i18n.t('miniExam.setup.sections')}</legend>
  <p class="muted" id="{id}-hint">{i18n.t('miniExam.setup.hint')}</p>
  <ol class="sections">
    {#each value.order as s, i (s)}
      {@const ok = isMiniExamCount(s, value[s])}
      {@const avail = available?.(s)}
      {@const name = i18n.t(`section.${s}`)}
      <li class="section">
        <label class="name" for="{id}-{s}">{name}</label>
        <span class="count">
          <input
            id="{id}-{s}"
            type="number"
            min="0"
            max={MINI_EXAM_LIMITS[s]}
            step="1"
            bind:value={value[s]}
            aria-invalid={!ok}
            aria-describedby="{id}-{s}-info {id}-hint"
          />
          <span class="muted">{i18n.t(unitLabel[s])}</span>
        </span>
        <span id="{id}-{s}-info" class={['info', ok && avail !== undefined && value[s] > avail && 'short']}>
          {#if !ok}
            {i18n.t('miniExam.setup.range', { max: MINI_EXAM_LIMITS[s] })}
          {:else if avail !== undefined && value[s] > avail}
            {i18n.t('miniExam.setup.short', { count: avail })}
          {:else if avail !== undefined}
            {i18n.t('miniExam.setup.available', { count: avail })}
          {/if}
        </span>
        <span class="move">
          <button
            type="button"
            class="icon"
            onclick={() => move(i, -1)}
            disabled={i === 0}
            aria-label={i18n.t('miniExam.setup.moveUp', { section: name })}>↑</button
          >
          <button
            type="button"
            class="icon"
            onclick={() => move(i, 1)}
            disabled={i === value.order.length - 1}
            aria-label={i18n.t('miniExam.setup.moveDown', { section: name })}>↓</button
          >
        </span>
      </li>
    {/each}
  </ol>
  <p class="reset">
    <Button variant="secondary" onclick={reset} disabled={isStandard}>{i18n.t('miniExam.setup.reset')}</Button>
  </p>
</fieldset>

<style>
  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  legend {
    margin-bottom: var(--space-2);
    font-weight: var(--font-weight-bold);
  }

  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  fieldset > .muted {
    margin: 0 0 var(--space-3);
  }

  .sections {
    display: grid;
    grid-template-columns: minmax(7rem, 1fr) auto minmax(9rem, 1.5fr) auto;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  /* Rows share the list's columns, so inputs line up. */
  .section {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: subgrid;
    align-items: center;
    gap: var(--space-2) var(--space-4);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
  }

  .name {
    font-weight: var(--font-weight-bold);
  }

  .count {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
  }

  input[type='number'] {
    width: 5rem;
    min-height: 2.5rem;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
  }

  input[aria-invalid='true'] {
    border-color: var(--color-danger);
  }

  .info {
    font-size: var(--font-size-sm);
    color: var(--color-text-muted);
  }

  .info.short {
    color: var(--color-danger);
  }

  .move {
    display: inline-flex;
    gap: var(--space-1);
  }

  .icon {
    min-width: 2.25rem;
    min-height: 2.25rem;
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    background: var(--color-bg);
    color: var(--color-text);
    font: inherit;
    cursor: pointer;
  }

  .icon:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  .reset {
    margin: var(--space-3) 0 0;
  }

  @media (max-width: 36rem) {
    .sections {
      grid-template-columns: 1fr auto;
    }
  }
</style>
