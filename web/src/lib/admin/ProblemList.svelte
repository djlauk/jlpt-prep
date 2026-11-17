<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import type { LoadProblem } from '../repository';

  interface Props {
    problems: LoadProblem[];
  }

  let { problems }: Props = $props();
</script>

<ul class="problems">
  {#each problems as p, i (i)}
    <li>
      <span class="where">
        {p.line > 0 ? i18n.t('library.problems.line', { line: p.line }) : i18n.t('library.problems.wholeFile')}
      </span>
      <!-- Validator messages are English (they quote YAML field names). -->
      <span lang="en">{p.message}</span>
    </li>
  {/each}
</ul>

<style>
  .problems {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
    padding: var(--space-1) 0;
    overflow-wrap: anywhere;
  }

  .where {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
    white-space: nowrap;
  }
</style>
