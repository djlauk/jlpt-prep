<!--
  Import a ZIP or YAML file: check it on the server (nothing written), show
  what would change, let the user resolve media conflicts, then apply.
-->
<script lang="ts">
  import { tick } from 'svelte';
  import Button from '../components/Button.svelte';
  import FileInput from '../components/FileInput.svelte';
  import Table from '../components/Table.svelte';
  import { i18n, message, type Message } from '../i18n/i18n.svelte';
  import { getRepository, RepositoryError, type ImportItem, type ImportPreview, type MediaChoice } from '../repository';
  import { errorInfo, serverMessage, type ErrorInfo } from './errors';
  import { applyOptions, canApply, conflicts, doneMessage, hasChanges, missingChoices } from './exchange';
  import ProblemList from './ProblemList.svelte';

  interface Props {
    /** Called after an import wrote files. */
    onimported: () => void;
  }

  let { onimported }: Props = $props();
  const repository = getRepository();
  const id = $props.id();

  let file = $state<File | null>(null);
  let preview = $state<ImportPreview | null>(null);
  let choices = $state<Record<string, MediaChoice>>({});
  let busy = $state<'checking' | 'applying' | null>(null);
  let error = $state<ErrorInfo | null>(null);
  let status = $state<Message | null>(null);
  let heading = $state<HTMLElement>();

  const mediaConflicts = $derived(preview ? conflicts(preview) : []);
  const unused = $derived(preview ? preview.media.filter((m) => m.status === 'unused').map((m) => m.name) : []);
  const mediaNew = $derived(preview ? preview.media.filter((m) => m.status === 'new').length : 0);
  const mediaSame = $derived(preview ? preview.media.filter((m) => m.status === 'unchanged').length : 0);
  const waitingForChoice = $derived(preview ? missingChoices(preview, choices).length > 0 : false);

  function discard() {
    if (preview) void repository.discardImport(preview.token).catch(() => undefined);
    preview = null;
  }

  async function check(f: File) {
    discard();
    file = f;
    choices = {};
    error = null;
    status = null;
    busy = 'checking';
    try {
      preview = await repository.previewImport(f, f.name);
      await tick();
      heading?.focus();
    } catch (err) {
      error = { message: message('admin.import.failed', { message: serverMessage(err) }), problems: [], stale: false };
      file = null;
    } finally {
      busy = null;
    }
  }

  async function apply() {
    if (!preview || !canApply(preview, choices)) return;
    busy = 'applying';
    error = null;
    try {
      const res = await repository.applyImport(preview.token, applyOptions(preview, choices));
      preview = null;
      file = null;
      status = doneMessage(res);
      onimported();
    } catch (err) {
      if (err instanceof RepositoryError && err.details.code === 'not-found') {
        preview = null;
        file = null;
        error = { message: message('admin.import.expired'), problems: [], stale: false };
      } else {
        error = errorInfo(err);
      }
    } finally {
      busy = null;
    }
  }

  function cancel() {
    discard();
    file = null;
    error = null;
  }

  function itemLabel(it: ImportItem): string {
    return it.kind === 'group' ? i18n.t('admin.import.kind.group', { count: it.questions }) : i18n.t('admin.import.kind.question');
  }
</script>

<h3>{i18n.t('admin.import.heading')}</h3>
<p class="muted">{i18n.t('admin.import.intro')}</p>
<FileInput accept=".zip,.yaml,.yml,application/zip" disabled={busy !== null} onpick={check}>{i18n.t('admin.import.pick')}</FileInput>

<p class="status" role="status">
  {#if busy === 'checking' && file}
    {i18n.t('admin.import.checking', { file: file.name })}
  {:else if status}
    {i18n.m(status)}
  {/if}
</p>

{#if error}
  <div class="notice" role="alert">
    <p>{i18n.m(error.message)}</p>
    {#if error.problems.length > 0}<ProblemList problems={error.problems} showFile />{/if}
    {#if error.stale && file}
      {@const f = file}
      <Button variant="secondary" onclick={() => check(f)}>{i18n.t('admin.import.checkAgain')}</Button>
    {/if}
  </div>
{/if}

{#if preview && file}
  <section class="preview" aria-labelledby="{id}-heading">
    <h4 id="{id}-heading" tabindex="-1" bind:this={heading}>{i18n.t('admin.import.previewHeading', { file: file.name })}</h4>
    <dl class="counts">
      <div><dt>{i18n.t('admin.import.count.new')}</dt><dd>{preview.counts.new}</dd></div>
      <div><dt>{i18n.t('admin.import.count.updated')}</dt><dd>{preview.counts.updated}</dd></div>
      <div><dt>{i18n.t('admin.import.count.unchanged')}</dt><dd>{preview.counts.unchanged}</dd></div>
      <div class:bad={preview.counts.skipped > 0}><dt>{i18n.t('admin.import.count.skipped')}</dt><dd>{preview.counts.skipped}</dd></div>
    </dl>

    {#if preview.problems.length > 0}
      <div class="notice">
        <p>{i18n.t('admin.import.problems')}</p>
        <ProblemList problems={preview.problems} showFile />
      </div>
    {/if}
    {#if preview.missingMedia.length > 0}
      <p class="notice">{i18n.t('admin.import.missingMedia', { files: preview.missingMedia.join(', ') })}</p>
    {/if}

    {#if preview.media.length > 0}
      <h5>{i18n.t('admin.import.media.heading')}</h5>
      <p>{i18n.t('admin.import.media.counts', { new: mediaNew, unchanged: mediaSame })}</p>
      {#each mediaConflicts as m (m.name)}
        <fieldset class="conflict">
          <legend>{i18n.t('admin.import.media.conflict', { name: m.name })}</legend>
          <label><input type="radio" name="{id}-{m.name}" value="keep-both" bind:group={choices[m.name]} /> {i18n.t('admin.import.media.keepBoth', { name: m.suggestion ?? '' })}</label>
          <label><input type="radio" name="{id}-{m.name}" value="replace" bind:group={choices[m.name]} /> {i18n.t('admin.import.media.replace')}</label>
          <label><input type="radio" name="{id}-{m.name}" value="skip" bind:group={choices[m.name]} /> {i18n.t('admin.import.media.skip')}</label>
        </fieldset>
      {/each}
      {#if unused.length > 0}
        <p class="muted">{i18n.t('admin.import.media.unused', { files: unused.join(', ') })}</p>
      {/if}
    {/if}

    {#if preview.items.length > 0}
      <details>
        <summary>{i18n.t('admin.import.items', { count: preview.items.length })}</summary>
        <Table label={i18n.t('admin.import.items', { count: preview.items.length })}>
          {#snippet head()}
            <tr>
              <th scope="col">{i18n.t('admin.import.col.status')}</th>
              <th scope="col">{i18n.t('admin.import.col.item')}</th>
              <th scope="col">{i18n.t('admin.import.col.from')}</th>
              <th scope="col">{i18n.t('admin.import.col.to')}</th>
            </tr>
          {/snippet}
          {#each preview.items as it, i (i)}
            <tr>
              <td class:bad={it.status === 'skipped'}>{i18n.t(`admin.import.status.${it.status}`)}</td>
              <td>{itemLabel(it)} <code>{it.id || i18n.t('admin.import.noId')}</code></td>
              <td><code>{it.file}</code> <span class="muted">{i18n.t('library.problems.line', { line: it.line })}</span></td>
              <td>{#if it.target}<code>{it.target}</code>{/if}</td>
            </tr>
          {/each}
        </Table>
      </details>
    {/if}

    {#if preview.blocked.length > 0}
      <div class="notice" role="alert">
        <p>{i18n.t('admin.import.blocked')}</p>
        <ProblemList problems={preview.blocked} showFile />
      </div>
    {:else if !hasChanges(preview)}
      <p>{i18n.t('admin.import.nothing')}</p>
    {:else if waitingForChoice}
      <p>{i18n.t('admin.import.chooseMedia')}</p>
    {/if}

    <div class="actions">
      {#if hasChanges(preview) && preview.blocked.length === 0}
        <Button disabled={busy !== null || waitingForChoice} onclick={apply}>
          {busy === 'applying'
            ? i18n.t('admin.import.applying')
            : preview.counts.skipped > 0
              ? i18n.t('admin.import.applyValid')
              : i18n.t('admin.import.apply')}
        </Button>
      {/if}
      <Button variant="secondary" disabled={busy !== null} onclick={cancel}>{i18n.t('admin.cancel')}</Button>
    </div>
  </section>
{/if}

<style>
  h3 {
    margin-bottom: var(--space-1);
    font-size: var(--font-size-md);
  }

  h4,
  h5 {
    margin: var(--space-4) 0 var(--space-2);
    font-size: var(--font-size-md);
  }

  .muted {
    color: var(--color-text-muted);
  }

  .status {
    min-height: 1.5em;
  }

  .preview {
    margin-top: var(--space-2);
    padding-top: var(--space-2);
    border-top: var(--border-width) solid var(--color-border);
  }

  .counts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-6);
    margin: 0;
  }

  .counts div {
    display: flex;
    gap: var(--space-2);
  }

  .counts dt {
    color: var(--color-text-muted);
  }

  .counts dd {
    margin: 0;
    font-weight: var(--font-weight-bold);
  }

  .bad {
    color: var(--color-danger);
  }

  .notice {
    margin: var(--space-3) 0;
    padding: var(--space-2) var(--space-3);
    border-left: calc(var(--border-width) * 4) solid var(--color-danger);
  }

  .conflict {
    display: grid;
    gap: var(--space-1);
    margin: var(--space-2) 0;
    padding: var(--space-2) var(--space-3);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-md);
  }

  details {
    margin: var(--space-3) 0;
  }

  summary {
    cursor: pointer;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin-top: var(--space-4);
  }
</style>
