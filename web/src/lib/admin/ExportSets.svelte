<!-- Choose sets and export them as one ZIP file with their media. -->
<script lang="ts">
  import Button from '../components/Button.svelte';
  import Checkbox from '../components/Checkbox.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n, message, type Message } from '../i18n/i18n.svelte';
  import { getRepository, type SetSummary } from '../repository';
  import { saveFile } from './download';
  import { serverMessage } from './errors';

  interface Props {
    sets: SetSummary[];
  }

  let { sets }: Props = $props();
  const repository = getRepository();

  let chosen = $state<string[]>([]);
  let busy = $state(false);
  let error = $state<Message | null>(null);

  // Sets removed by a reload drop out of the choice.
  const selected = $derived(chosen.filter((id) => sets.some((s) => s.id === id)));
  const all = $derived(sets.length > 0 && selected.length === sets.length);

  function toggle(id: string, on: boolean) {
    chosen = on ? [...selected, id] : selected.filter((x) => x !== id);
  }

  async function exportZip() {
    busy = true;
    error = null;
    try {
      saveFile(await repository.exportSets(selected));
    } catch (err) {
      error = message('admin.export.failed', { message: serverMessage(err) });
    } finally {
      busy = false;
    }
  }
</script>

<h3>{i18n.t('admin.export.heading')}</h3>
<p class="muted">{i18n.t('admin.export.intro')}</p>
<div class="choices">
  <Checkbox checked={all} onchange={(on) => (chosen = on ? sets.map((s) => s.id) : [])}>
    <strong>{i18n.t('admin.export.all')}</strong>
  </Checkbox>
  {#each sets as s (s.id)}
    <Checkbox checked={selected.includes(s.id)} onchange={(on) => toggle(s.id, on)}>
      <Furigana text={s.title} /> <code class="muted">{s.id}</code>
    </Checkbox>
  {/each}
</div>
<Button disabled={busy || selected.length === 0} onclick={exportZip}>
  {busy ? i18n.t('admin.export.busy') : i18n.t('admin.export.zip')}
</Button>
{#if error}<p role="alert">{i18n.m(error)}</p>{/if}

<style>
  h3 {
    margin-bottom: var(--space-1);
    font-size: var(--font-size-md);
  }

  .muted {
    color: var(--color-text-muted);
  }

  .choices {
    display: grid;
    gap: var(--space-2);
    margin: var(--space-3) 0 var(--space-4);
  }
</style>
