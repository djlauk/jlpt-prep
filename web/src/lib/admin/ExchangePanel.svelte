<!-- Export and import on the Question sets page. -->
<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import type { SetSummary } from '../repository';
  import ExportSets from './ExportSets.svelte';
  import ImportFile from './ImportFile.svelte';

  interface Props {
    sets: SetSummary[];
    onimported: () => void;
  }

  let { sets, onimported }: Props = $props();
</script>

<section class="card" aria-labelledby="exchange-heading">
  <h2 id="exchange-heading">{i18n.t('admin.exchange.heading')}</h2>
  <p>{i18n.t('admin.exchange.intro')}</p>
  <div class="parts">
    {#if sets.length > 0}
      <div><ExportSets {sets} /></div>
    {/if}
    <div><ImportFile {onimported} /></div>
  </div>
</section>

<style>
  .card {
    margin-top: var(--space-6);
    padding: var(--space-4) var(--space-6);
    background: var(--color-surface);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-lg);
  }

  .card h2 {
    margin-top: 0;
    font-size: var(--font-size-lg);
  }

  .parts {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr));
    gap: var(--space-6);
    align-items: start;
  }

  .parts > div {
    min-width: 0;
  }
</style>
