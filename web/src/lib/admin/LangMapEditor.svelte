<!-- Edits a language map (explanation, alt text): one row per language. -->
<script lang="ts">
  import Button from '../components/Button.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import type { LangRow } from './model';

  interface Props {
    legend: string;
    rows: LangRow[];
    /** Language for a new row when none exists yet. */
    defaultLanguage: string;
    /** Languages the set uses; a new row takes the first one missing. */
    languages: string[];
    multiline?: boolean | undefined;
  }

  let { legend, rows = $bindable(), defaultLanguage, languages, multiline = true }: Props = $props();
  const id = $props.id();

  function add() {
    const used = rows.map((r) => r.lang);
    const next = [defaultLanguage, ...languages].find((l) => l && !used.includes(l)) ?? '';
    rows = [...rows, { lang: next, text: '' }];
  }

  function remove(i: number) {
    rows = rows.filter((_, j) => j !== i);
  }
</script>

<fieldset class="langmap">
  <legend>{legend}</legend>
  {#each rows as row, i (i)}
    <div class="row">
      <label class="lang">
        <span class="visually-hidden">{i18n.t('admin.lang.code')}</span>
        <input class="control" bind:value={row.lang} maxlength="2" size="3" autocomplete="off" aria-label={i18n.t('admin.lang.code')} />
      </label>
      <div class="text">
        {#if multiline}
          <textarea class="control" bind:value={row.text} rows="2" lang={row.lang || undefined} aria-label={i18n.t('admin.lang.text', { lang: row.lang })}></textarea>
        {:else}
          <input class="control" bind:value={row.text} lang={row.lang || undefined} aria-label={i18n.t('admin.lang.text', { lang: row.lang })} />
        {/if}
        {#if row.text.includes('[')}
          <p class="preview" lang={row.lang || undefined}><Furigana text={row.text} show /></p>
        {/if}
      </div>
      <Button variant="secondary" onclick={() => remove(i)} aria-label={i18n.t('admin.lang.remove', { lang: row.lang })}>✕</Button>
    </div>
  {/each}
  <div>
    <Button variant="secondary" onclick={add} aria-describedby="{id}-hint">{i18n.t('admin.lang.add')}</Button>
    <span id="{id}-hint" class="hint">{i18n.t('admin.lang.hint')}</span>
  </div>
</fieldset>

<style>
  .langmap {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    border: 0;
    min-width: 0;
  }

  legend {
    margin-bottom: var(--space-1);
    font-weight: var(--font-weight-bold);
    font-size: var(--font-size-sm);
  }

  .row {
    display: grid;
    grid-template-columns: 4rem 1fr auto;
    gap: var(--space-2);
    align-items: start;
  }

  .text {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
  }

  .preview {
    margin: 0;
    color: var(--color-text-muted);
  }

  .hint {
    margin-left: var(--space-2);
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }
</style>
