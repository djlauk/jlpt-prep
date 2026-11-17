<!-- Picks an existing media file of one kind or uploads a new one. -->
<script lang="ts">
  import Field from '../components/Field.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import { getRepository, type MediaFile } from '../repository';
  import MediaUpload from './MediaUpload.svelte';

  interface Props {
    label: string;
    kind: 'image' | 'audio';
    /** File name; '' = none. */
    value: string;
    files: MediaFile[];
    /** After an upload: the parent reloads the media list. */
    onuploaded: (name: string) => void;
  }

  let { label, kind, value = $bindable(), files, onuploaded }: Props = $props();
  const repository = getRepository();

  const names = $derived(files.filter((f) => f.kind === kind).map((f) => f.name));
  // A name from the file that is not (yet) in media/ still shows as chosen.
  const options = $derived(value && !names.includes(value) ? [value, ...names] : names);
  const missing = $derived(value !== '' && !names.includes(value));
</script>

<div class="picker">
  <Field {label} error={missing ? i18n.t('admin.media.missing', { name: value }) : undefined}>
    {#snippet children(id, describedby)}
      <select {id} class="control" bind:value aria-describedby={describedby}>
        <option value="">{i18n.t('admin.media.none')}</option>
        {#each options as n (n)}
          <option value={n}>{n}</option>
        {/each}
      </select>
    {/snippet}
  </Field>
  <div class="actions">
    <MediaUpload
      {kind}
      onuploaded={(name) => {
        value = name;
        onuploaded(name);
      }}
    />
  </div>
  {#if value && !missing}
    {#if kind === 'image'}
      <img class="thumb" src={repository.mediaUrl(value)} alt="" />
    {:else}
      <audio class="audio" controls preload="none" src={repository.mediaUrl(value)}></audio>
    {/if}
  {/if}
</div>

<style>
  .picker {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
  }

  .picker :global(.field) {
    width: 100%;
  }

  .thumb {
    max-width: 12rem;
    max-height: 8rem;
    padding: var(--space-1);
    background: var(--color-media-bg);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
  }

  .audio {
    max-width: 100%;
  }
</style>
