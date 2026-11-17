<script lang="ts">
  import Button from '../components/Button.svelte';
  import Checkbox from '../components/Checkbox.svelte';
  import Dialog from '../components/Dialog.svelte';
  import Table from '../components/Table.svelte';
  import { i18n, message, type Message } from '../i18n/i18n.svelte';
  import { getRepository, RepositoryError, type MediaFile, type MediaList } from '../repository';
  import { routeHref } from '../router/router.svelte';
  import MediaUpload from './MediaUpload.svelte';

  interface Props {
    /** Changing it lists the media folder again (Reload, after an import). */
    version?: number | undefined;
  }

  let { version = 0 }: Props = $props();
  const repository = getRepository();

  let list = $state<MediaList | null>(null);
  let loadError = $state('');
  let orphansOnly = $state(false);
  let confirm = $state<MediaFile | null>(null);
  let status = $state<Message | null>(null);

  const files = $derived(list ? list.files.filter((f) => !orphansOnly || f.usedBy.length === 0) : []);
  const orphanCount = $derived(list ? list.files.filter((f) => f.usedBy.length === 0).length : 0);
  const canDelete = $derived(list !== null && list.unscanned.length === 0);

  async function load() {
    try {
      list = await repository.listMedia();
      loadError = '';
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    }
  }

  $effect(() => {
    void version;
    void load();
  });

  async function remove(f: MediaFile) {
    confirm = null;
    try {
      await repository.deleteMedia(f.name);
      status = message('admin.media.deleted', { name: f.name });
    } catch (err) {
      status = message('admin.media.deleteFailed', {
        message: err instanceof RepositoryError ? (err.details.serverMessage ?? err.message) : String(err),
      });
    }
    await load();
  }

  async function uploaded(name: string) {
    status = message('admin.media.uploaded', { name });
    await load();
  }

  function size(bytes: number): string {
    const fmt = new Intl.NumberFormat(i18n.locale, { maximumFractionDigits: 1 });
    return bytes >= 1 << 20 ? `${fmt.format(bytes / (1 << 20))} MB` : `${fmt.format(Math.max(1, Math.round(bytes / 1024)))} KB`;
  }
</script>

<section class="card" aria-labelledby="media-heading">
  <h2 id="media-heading">{i18n.t('admin.media.heading')}</h2>
  <p class="muted">{i18n.t('admin.media.intro')}</p>
  {#if loadError}
    <p role="alert">{i18n.t('library.error', { message: loadError })}</p>
  {:else if list}
    <div class="toolbar">
      <MediaUpload kind="any" onuploaded={uploaded} />
      <Checkbox checked={orphansOnly} onchange={(v) => (orphansOnly = v)}>
        {i18n.t('admin.media.orphansOnly', { count: orphanCount })}
      </Checkbox>
    </div>
    <p class="status" role="status">{status ? i18n.m(status) : ''}</p>
    {#if list.unscanned.length > 0}
      <p class="notice">{i18n.t('admin.media.unscanned', { files: list.unscanned.join(', ') })}</p>
    {/if}
    {#if files.length === 0}
      <p>{orphansOnly ? i18n.t('admin.media.noOrphans') : i18n.t('admin.media.empty')}</p>
    {:else}
      <Table label={i18n.t('admin.media.heading')}>
        {#snippet head()}
          <tr>
            <th scope="col">{i18n.t('admin.media.col.name')}</th>
            <th scope="col">{i18n.t('admin.media.col.kind')}</th>
            <th scope="col">{i18n.t('admin.media.col.size')}</th>
            <th scope="col">{i18n.t('admin.media.col.usedBy')}</th>
            <th scope="col"><span class="visually-hidden">{i18n.t('admin.col.actions')}</span></th>
          </tr>
        {/snippet}
        {#each files as f (f.name)}
          <tr>
            <td><a href={repository.mediaUrl(f.name)} target="_blank" rel="noopener"><code>{f.name}</code></a></td>
            <td>{i18n.t(f.kind === 'image' ? 'admin.media.image' : 'admin.media.audio')}</td>
            <td class="num">{size(f.size)}</td>
            <td>
              {#if f.usedBy.length === 0}
                <span class="orphan">{i18n.t('admin.media.orphan')}</span>
              {:else}
                <ul class="uses">
                  {#each f.usedBy as u, i (i)}
                    <li><a href={u.id ? routeHref('library', u.set, u.id) : routeHref('library', u.set)}>{u.set}</a></li>
                  {/each}
                </ul>
              {/if}
            </td>
            <td>
              {#if f.usedBy.length === 0}
                <Button variant="secondary" disabled={!canDelete} onclick={() => (confirm = f)}>{i18n.t('admin.delete')}</Button>
              {/if}
            </td>
          </tr>
        {/each}
      </Table>
    {/if}
  {:else}
    <p aria-busy="true">{i18n.t('home.loading')}</p>
  {/if}
</section>

<Dialog open={confirm !== null} title={i18n.t('admin.media.deleteTitle')} oncancel={() => (confirm = null)}>
  <p>{i18n.t('admin.media.deleteText', { name: confirm?.name ?? '' })}</p>
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (confirm = null)}>{i18n.t('admin.cancel')}</Button>
    <Button onclick={() => confirm && remove(confirm)}>{i18n.t('admin.delete')}</Button>
  {/snippet}
</Dialog>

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

  .muted {
    color: var(--color-text-muted);
  }

  .toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-6);
  }

  .status {
    min-height: 1.5em;
  }

  .notice {
    padding: var(--space-2) var(--space-3);
    border-left: calc(var(--border-width) * 4) solid var(--color-danger);
  }

  .num {
    white-space: nowrap;
  }

  .orphan {
    color: var(--color-text-muted);
    font-style: italic;
  }

  .uses {
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
