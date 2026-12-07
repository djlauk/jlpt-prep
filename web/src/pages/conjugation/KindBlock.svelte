<!--
  One kind (verbs or adjectives) of the conjugation setup as a collapsible
  section: its levels and its forms, grouped by form level. The header
  summarizes the choice, so the section rarely needs opening.
-->
<script lang="ts" generics="K extends FormKey">
  import type { FormInfo, FormKey, FormLevel } from '../../lib/conjugation/forms';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import SetupSection from './SetupSection.svelte';

  interface Props {
    /** Heading of the section, e.g. "Verbs". */
    title: string;
    /** Whether the kind is drilled; an inactive section is dimmed. */
    active: boolean;
    /** Words per level, for the level choices. */
    counts: Record<string, number>;
    /** Label of a level's word count. */
    countLabel: (n: number) => string;
    /** All forms of this kind, in drill order. */
    all: readonly FormInfo<K>[];
    summary: string;
    open: boolean;
    levels: string[];
    forms: K[];
  }

  let {
    title,
    active,
    counts,
    countLabel,
    all,
    summary,
    open = $bindable(),
    levels = $bindable(),
    forms = $bindable(),
  }: Props = $props();

  const id = $props.id();
  const LEVELS = ['N5', 'N4', 'N3', 'N2', 'N1'];
  const FORM_LEVELS: FormLevel[] = ['N5', 'N4'];

  // Keep the drill order, whatever order the boxes were ticked in.
  function setForms(keys: Iterable<K>) {
    const set = new Set(keys);
    forms = all.filter((f) => set.has(f.key)).map((f) => f.key);
  }

  function toggleLevelForms(level: FormLevel, on: boolean) {
    const these = all.filter((f) => f.level === level).map((f) => f.key);
    setForms(on ? [...forms, ...these] : forms.filter((k) => !these.includes(k)));
  }
</script>

<SetupSection {title} {summary} {active} bind:open>
  <fieldset>
    <legend>{i18n.t('conjugation.setup.levels')}</legend>
    <div class="choices">
      {#each LEVELS as l (l)}
        {@const n = counts[l] ?? 0}
        <label class={['choice', levels.includes(l) && 'selected']}>
          <input type="checkbox" name="{id}-level" value={l} bind:group={levels} disabled={n === 0} />
          <span>{l}</span>
          <span class="count">{countLabel(n)}</span>
        </label>
      {/each}
    </div>
  </fieldset>

  {#each FORM_LEVELS as fl (fl)}
    {@const these = all.filter((f) => f.level === fl)}
    {@const allOn = these.every((f) => forms.includes(f.key))}
    <fieldset>
      <legend>{i18n.t('conjugation.setup.forms', { level: fl })}</legend>
      <label class="all">
        <input type="checkbox" checked={allOn} onchange={(e) => toggleLevelForms(fl, e.currentTarget.checked)} />
        <span>{i18n.t('conjugation.setup.allForms', { level: fl })}</span>
      </label>
      <div class="choices">
        {#each these as f (f.key)}
          <label class={['choice', forms.includes(f.key) && 'selected']}>
            <input
              type="checkbox"
              checked={forms.includes(f.key)}
              onchange={(e) => setForms(e.currentTarget.checked ? [...forms, f.key] : forms.filter((k) => k !== f.key))}
            />
            <span>{i18n.t(`conjugation.form.${f.key}`)}</span>
            <span class="pattern" lang="ja">{f.pattern}</span>
          </label>
        {/each}
      </div>
    </fieldset>
  {/each}
</SetupSection>

<style>
  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }

  /* Small group headings instead of frames. */
  legend {
    margin-bottom: var(--space-2);
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-bold);
  }

  .pattern,
  .count {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .all {
    display: inline-flex;
    gap: var(--space-2);
    margin-bottom: var(--space-2);
    cursor: pointer;
  }

  .choices {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .choice {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
    cursor: pointer;
  }

  .choice.selected {
    border-color: var(--color-primary);
    box-shadow: inset 0 0 0 1px var(--color-primary);
  }

  .choice:has(input:disabled) {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
