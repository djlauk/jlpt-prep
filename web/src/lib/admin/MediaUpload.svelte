<!--
  Upload flow: pick a file, confirm a clean name, then store it. A different
  file with the same name is never replaced silently: the user picks
  "save under new name" or "replace".
-->
<script lang="ts">
  import Button from '../components/Button.svelte';
  import Dialog from '../components/Dialog.svelte';
  import FileInput from '../components/FileInput.svelte';
  import TextField from '../components/TextField.svelte';
  import { i18n, message, type Message } from '../i18n/i18n.svelte';
  import { getRepository, RepositoryError, type OnConflict } from '../repository';
  import { sanitizeMediaName } from './model';

  interface Props {
    kind: 'image' | 'audio' | 'any';
    /** Called with the stored file name. */
    onuploaded: (name: string) => void;
    disabled?: boolean | undefined;
  }

  let { kind, onuploaded, disabled }: Props = $props();
  const repository = getRepository();

  const ACCEPT = {
    image: '.png,.jpg,.jpeg,.webp,.svg',
    audio: '.mp3,.ogg',
    any: '.png,.jpg,.jpeg,.webp,.svg,.mp3,.ogg',
  };

  let step = $state<'closed' | 'name' | 'conflict'>('closed');
  let busy = $state(false);
  let file = $state<File | null>(null);
  let name = $state('');
  let suggestion = $state('');
  let error = $state<Message | null>(null);

  function pick(f: File) {
    file = f;
    name = sanitizeMediaName(f.name);
    error = name === '' ? message('admin.media.badType') : null;
    step = 'name';
  }

  function close() {
    step = 'closed';
    file = null;
    busy = false;
  }

  async function upload(onConflict: OnConflict) {
    if (!file || name.trim() === '') return;
    busy = true;
    error = null;
    try {
      const res = await repository.uploadMedia(file, name.trim(), onConflict);
      close();
      onuploaded(res.name);
    } catch (err) {
      busy = false;
      if (err instanceof RepositoryError && err.details.code === 'media-exists') {
        suggestion = err.details.suggestion ?? '';
        step = 'conflict';
        return;
      }
      step = 'name';
      error =
        err instanceof RepositoryError && err.details.code === 'too-large'
          ? message('admin.media.tooLarge')
          : message('admin.media.uploadFailed', { message: err instanceof RepositoryError ? (err.details.serverMessage ?? err.message) : String(err) });
    }
  }
</script>

<FileInput accept={ACCEPT[kind]} {disabled} onpick={pick}>{i18n.t('admin.media.upload')}</FileInput>

<Dialog open={step === 'name'} title={i18n.t('admin.media.uploadTitle')} oncancel={close}>
  <p class="muted">{file?.name}</p>
  <TextField label={i18n.t('admin.media.name')} bind:value={name} hint={i18n.t('admin.media.nameHint')} error={error ? i18n.m(error) : undefined} />
  {#snippet actions()}
    <Button onclick={() => upload('')} disabled={busy || name.trim() === ''}>{i18n.t('admin.media.save')}</Button>
    <Button variant="secondary" onclick={close}>{i18n.t('admin.cancel')}</Button>
  {/snippet}
</Dialog>

<Dialog open={step === 'conflict'} title={i18n.t('admin.media.conflictTitle')} oncancel={close}>
  <p>{i18n.t('admin.media.conflictText', { name })}</p>
  {#snippet actions()}
    <Button onclick={() => upload('rename')} disabled={busy}>{i18n.t('admin.media.saveAs', { name: suggestion })}</Button>
    <Button variant="secondary" onclick={() => upload('replace')} disabled={busy}>{i18n.t('admin.media.replace')}</Button>
    <Button variant="secondary" onclick={close}>{i18n.t('admin.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
    overflow-wrap: anywhere;
  }
</style>
