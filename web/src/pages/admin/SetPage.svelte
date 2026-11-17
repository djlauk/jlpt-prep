<!-- One set: header form, filterable question table, delete. -->
<script lang="ts">
  import { errorInfo, type ErrorInfo } from '../../lib/admin/errors';
  import { flash, takeFlash } from '../../lib/admin/flash.svelte';
  import {
    allTags,
    filterRows,
    headerFromRaw,
    headerToRaw,
    LEVELS,
    NO_FILTER,
    rows,
    setLanguages,
    type Filter,
    type HeaderForm,
    type Row,
  } from '../../lib/admin/model';
  import ProblemList from '../../lib/admin/ProblemList.svelte';
  import { adminHref } from '../../lib/admin/view';
  import { saveFile } from '../../lib/admin/download';
  import Button from '../../lib/components/Button.svelte';
  import Checkbox from '../../lib/components/Checkbox.svelte';
  import Dialog from '../../lib/components/Dialog.svelte';
  import Field from '../../lib/components/Field.svelte';
  import Table from '../../lib/components/Table.svelte';
  import TextField from '../../lib/components/TextField.svelte';
  import Furigana from '../../lib/furigana/Furigana.svelte';
  import { i18n, message, type Message } from '../../lib/i18n/i18n.svelte';
  import { getRepository, SECTIONS, type RawSet, type Section } from '../../lib/repository';
  import { router, routeHref } from '../../lib/router/router.svelte';

  interface Props {
    set: string;
  }

  let { set }: Props = $props();
  const repository = getRepository();

  let raw = $state<RawSet | null>(null);
  let loadError = $state<ErrorInfo | null>(null);
  let header = $state<HeaderForm>({ title: '', level: '', section: '', defaultLanguage: '' });
  let headerError = $state<ErrorInfo | null>(null);
  let busy = $state(false);
  let status = $state<Message | null>(takeFlash());
  let filter = $state<Filter>({ ...NO_FILTER });
  let confirmItem = $state<Row | null>(null);
  let confirmSet = $state(false);
  let actionError = $state<ErrorInfo | null>(null);

  const allRows = $derived(raw ? rows(raw) : []);
  const visible = $derived(filterRows(allRows, filter));
  const tags = $derived(allTags(allRows));
  const languages = $derived(raw ? setLanguages(raw) : []);
  const questionCount = $derived(allRows.filter((r) => r.kind === 'question').length);
  const shownCount = $derived(visible.filter((r) => r.kind === 'question').length);

  async function load() {
    try {
      raw = await repository.getRawSet(set);
      header = headerFromRaw(raw.header);
      loadError = null;
    } catch (err) {
      loadError = errorInfo(err);
    }
  }

  $effect(() => {
    void load();
  });

  async function saveHeader(e: SubmitEvent) {
    e.preventDefault();
    if (!raw) return;
    busy = true;
    headerError = null;
    try {
      raw = await repository.updateSetHeader(set, raw.revision, headerToRaw(header));
      header = headerFromRaw(raw.header);
      status = message('admin.saved');
    } catch (err) {
      headerError = errorInfo(err);
    } finally {
      busy = false;
    }
  }

  async function deleteItem(r: Row) {
    confirmItem = null;
    if (!raw) return;
    actionError = null;
    try {
      raw = await repository.deleteItem(set, raw.revision, r.id);
      status = message(r.kind === 'group' ? 'admin.groupDeleted' : 'admin.questionDeleted');
    } catch (err) {
      actionError = errorInfo(err);
    }
  }

  async function deleteSet() {
    confirmSet = false;
    if (!raw) return;
    try {
      const backup = await repository.deleteSet(set, raw.revision);
      flash.message = message('admin.setDeleted', { name: set, backup });
      router.go('library');
    } catch (err) {
      actionError = errorInfo(err);
    }
  }

  async function exportAs(format: 'zip' | 'yaml') {
    actionError = null;
    try {
      saveFile(await repository.exportSets([set], format));
    } catch (err) {
      actionError = errorInfo(err);
    }
  }

  const sectionName = (s: string) => ((SECTIONS as readonly string[]).includes(s) ? i18n.t(`section.${s as Section}`) : s);
  const formatName = (f: Row['format']) => (f === 'ordering' ? i18n.t('admin.q.ordering') : f === 'choice' ? i18n.t('admin.q.choice') : '');
</script>

<p class="crumbs"><a href={routeHref('library')}>{i18n.t('admin.backToLibrary')}</a></p>

{#if loadError}
  <p role="alert">{i18n.m(loadError.message)}</p>
{:else if !raw}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else}
  <section class="intro">
    <h1><Furigana text={header.title || set} /></h1>
    <p class="muted"><code>{set}</code></p>
    <div class="toolbar">
      <Button variant="secondary" disabled={!raw.editable} onclick={() => exportAs('zip')}>{i18n.t('admin.export.zip')}</Button>
      <Button variant="secondary" onclick={() => exportAs('yaml')}>{i18n.t('admin.export.yaml')}</Button>
    </div>
    <p class="status" role="status">{status ? i18n.m(status) : ''}</p>
  </section>

  {#if !raw.editable}
    <section class="card notice">
      <h2>{i18n.t('admin.readOnly.heading')}</h2>
      <p>{i18n.t('admin.readOnly.text')}</p>
      <p lang="en"><code>{raw.readOnlyReason}</code></p>
    </section>
  {/if}

  {#if raw.problems.length > 0}
    <section class="card notice" aria-labelledby="set-problems">
      <h2 id="set-problems">{i18n.t('library.problems.heading', { count: raw.problems.length })}</h2>
      <p>{i18n.t('admin.problems.intro')}</p>
      <ProblemList problems={raw.problems} />
    </section>
  {/if}

  {#if actionError}
    <section class="card notice" role="alert">
      <p>{i18n.m(actionError.message)}</p>
      {#if actionError.problems.length > 0}<ProblemList problems={actionError.problems} />{/if}
      {#if actionError.stale}<Button variant="secondary" onclick={load}>{i18n.t('admin.reloadFile')}</Button>{/if}
    </section>
  {/if}

  {#if raw.editable}
    <form class="card" onsubmit={saveHeader} aria-labelledby="header-heading">
      <h2 id="header-heading">{i18n.t('admin.header.heading')}</h2>
      <div class="grid">
        <TextField label={i18n.t('admin.header.title')} bind:value={header.title} />
        <Field label={i18n.t('admin.q.level')}>
          {#snippet children(id, describedby)}
            <select {id} class="control" bind:value={header.level} aria-describedby={describedby}>
              {#each LEVELS as l (l)}<option value={l}>{l}</option>{/each}
            </select>
          {/snippet}
        </Field>
        <Field label={i18n.t('admin.header.section')} hint={i18n.t('admin.header.sectionHint')}>
          {#snippet children(id, describedby)}
            <select {id} class="control" bind:value={header.section} aria-describedby={describedby}>
              <option value="">{i18n.t('admin.notSet')}</option>
              {#each SECTIONS as s (s)}<option value={s}>{i18n.t(`section.${s}`)}</option>{/each}
            </select>
          {/snippet}
        </Field>
        <TextField label={i18n.t('admin.header.language')} bind:value={header.defaultLanguage} hint={i18n.t('admin.header.languageHint')} />
      </div>
      {#if headerError}
        <div role="alert">
          <p>{i18n.m(headerError.message)}</p>
          {#if headerError.problems.length > 0}<ProblemList problems={headerError.problems} />{/if}
          {#if headerError.stale}<Button variant="secondary" onclick={load}>{i18n.t('admin.reloadFile')}</Button>{/if}
        </div>
      {/if}
      <div class="actions">
        <Button type="submit" disabled={busy}>{i18n.t('admin.save')}</Button>
      </div>
    </form>
  {/if}

  <section class="card" aria-labelledby="items-heading">
    <h2 id="items-heading">{i18n.t('admin.items.heading', { shown: shownCount, count: questionCount })}</h2>
    {#if raw.editable}
      <div class="actions">
        <a class="button-link" href={adminHref({ kind: 'new-question', set, groupId: null })}>{i18n.t('admin.addQuestion')}</a>
        <a class="button-link secondary" href={adminHref({ kind: 'new-group', set })}>{i18n.t('admin.addGroup')}</a>
      </div>
    {/if}

    <div class="filters" role="group" aria-label={i18n.t('admin.filter.label')}>
      <Field label={i18n.t('admin.q.section')}>
        {#snippet children(id)}
          <select {id} class="control" bind:value={filter.section}>
            <option value="">{i18n.t('admin.filter.all')}</option>
            {#each SECTIONS as s (s)}<option value={s}>{i18n.t(`section.${s}`)}</option>{/each}
          </select>
        {/snippet}
      </Field>
      <Field label={i18n.t('admin.q.level')}>
        {#snippet children(id)}
          <select {id} class="control" bind:value={filter.level}>
            <option value="">{i18n.t('admin.filter.all')}</option>
            {#each LEVELS as l (l)}<option value={l}>{l}</option>{/each}
          </select>
        {/snippet}
      </Field>
      <Field label={i18n.t('admin.filter.language')}>
        {#snippet children(id)}
          <select {id} class="control" bind:value={filter.language}>
            <option value="">{i18n.t('admin.filter.all')}</option>
            {#each languages as l (l)}<option value={l}>{l}</option>{/each}
          </select>
        {/snippet}
      </Field>
      <Field label={i18n.t('admin.q.tags')}>
        {#snippet children(id)}
          <select {id} class="control" bind:value={filter.tag}>
            <option value="">{i18n.t('admin.filter.all')}</option>
            {#each tags as t (t)}<option value={t}>{t}</option>{/each}
          </select>
        {/snippet}
      </Field>
      <div class="checks">
        <Checkbox checked={filter.missingOnly} onchange={(v) => (filter.missingOnly = v)}>{i18n.t('admin.filter.missing')}</Checkbox>
        <Checkbox checked={filter.problemsOnly} onchange={(v) => (filter.problemsOnly = v)}>{i18n.t('admin.filter.problems')}</Checkbox>
      </div>
    </div>

    {#if visible.length === 0}
      <p>{allRows.length === 0 ? i18n.t('admin.items.empty') : i18n.t('admin.items.noMatch')}</p>
    {:else}
      <Table label={i18n.t('admin.items.label')}>
        {#snippet head()}
          <tr>
            <th scope="col">{i18n.t('admin.q.section')}</th>
            <th scope="col">{i18n.t('admin.q.level')}</th>
            <th scope="col">{i18n.t('admin.items.col.text')}</th>
            <th scope="col">{i18n.t('admin.q.tags')}</th>
            <th scope="col">{i18n.t('admin.items.col.translations')}</th>
            <th scope="col"><span class="visually-hidden">{i18n.t('admin.col.actions')}</span></th>
          </tr>
        {/snippet}
        {#each visible as r (r.kind + r.id + r.line)}
          <tr class={{ group: r.kind === 'group', child: r.groupId !== null }}>
            <td>
              {sectionName(r.section)}
              {#if r.kind === 'group'}<span class="badge">{i18n.t('admin.items.group')}</span>{/if}
            </td>
            <td>{r.level}</td>
            <td class="text">
              <span class="summary" lang="ja"><Furigana text={r.summary || '—'} /></span>
              {#if r.kind === 'question'}<span class="muted">{formatName(r.format)}</span>{/if}
              {#if r.problems > 0}<span class="problem">{i18n.t('admin.items.problems', { count: r.problems })}</span>{/if}
            </td>
            <td>{r.tags.join(', ')}</td>
            <td>
              {#if r.kind === 'question'}
                {#each r.languages as l (l)}<span class="lang">{l}</span>{/each}
                {#each r.missing as l (l)}<span class="lang missing" title={i18n.t('admin.items.missing', { lang: l })}>{l} ✕</span>{/each}
              {/if}
            </td>
            <td class="row-actions">
              {#if r.editable && raw.editable}
                <a href={adminHref({ kind: 'edit', set, id: r.id })}>{i18n.t('admin.edit')}</a>
                {#if r.kind === 'group'}
                  <a href={adminHref({ kind: 'new-question', set, groupId: r.id })}>{i18n.t('admin.addToGroup')}</a>
                {/if}
                <button type="button" class="link" onclick={() => (confirmItem = r)}>{i18n.t('admin.delete')}</button>
              {:else}
                <span class="muted">{i18n.t('admin.items.handOnly', { line: r.line })}</span>
              {/if}
            </td>
          </tr>
        {/each}
      </Table>
    {/if}
  </section>

  {#if raw.editable}
    <section class="card danger" aria-labelledby="delete-heading">
      <h2 id="delete-heading">{i18n.t('admin.deleteSet.heading')}</h2>
      <p>{i18n.t('admin.deleteSet.text')}</p>
      <Button variant="secondary" onclick={() => (confirmSet = true)}>{i18n.t('admin.deleteSet.button')}</Button>
    </section>
  {/if}
{/if}

<Dialog open={confirmItem !== null} title={i18n.t(confirmItem?.kind === 'group' ? 'admin.confirm.groupTitle' : 'admin.confirm.questionTitle')} oncancel={() => (confirmItem = null)}>
  {#if confirmItem}
    <p lang="ja"><Furigana text={confirmItem.summary || confirmItem.id} /></p>
    <p>{i18n.t(confirmItem.kind === 'group' ? 'admin.confirm.groupText' : 'admin.confirm.questionText')}</p>
  {/if}
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (confirmItem = null)}>{i18n.t('admin.cancel')}</Button>
    <Button onclick={() => confirmItem && deleteItem(confirmItem)}>{i18n.t('admin.delete')}</Button>
  {/snippet}
</Dialog>

<Dialog open={confirmSet} title={i18n.t('admin.deleteSet.confirmTitle')} oncancel={() => (confirmSet = false)}>
  <p>{i18n.t('admin.deleteSet.confirmText', { name: set })}</p>
  {#snippet actions()}
    <Button variant="secondary" onclick={() => (confirmSet = false)}>{i18n.t('admin.cancel')}</Button>
    <Button onclick={deleteSet}>{i18n.t('admin.deleteSet.button')}</Button>
  {/snippet}
</Dialog>

<style>
  .crumbs {
    margin-top: 0;
    font-size: var(--font-size-sm);
  }

  .intro h1 {
    margin: 0;
    font-size: var(--font-size-xl);
  }

  .muted {
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
  }

  .status {
    min-height: 1.5em;
    margin-bottom: 0;
  }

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

  .notice {
    border-color: var(--color-danger);
    border-left-width: calc(var(--border-width) * 4);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
    gap: var(--space-4);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin: var(--space-4) 0;
  }

  .button-link {
    display: inline-flex;
    align-items: center;
    min-height: 2.5rem;
    padding: var(--space-2) var(--space-4);
    border: var(--border-width) solid transparent;
    border-radius: var(--radius-md);
    background: var(--color-primary);
    color: var(--color-on-primary);
    font-weight: var(--font-weight-bold);
    text-decoration: none;
  }

  .button-link:hover {
    background: var(--color-primary-hover);
    color: var(--color-on-primary);
  }

  .button-link.secondary {
    background: var(--color-surface);
    color: var(--color-text);
    border-color: var(--color-border);
  }

  .filters {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
    gap: var(--space-3);
    align-items: end;
    margin-bottom: var(--space-4);
  }

  .checks {
    display: grid;
    gap: var(--space-1);
  }

  tr.group td {
    background: var(--color-bg);
    font-weight: var(--font-weight-bold);
  }

  tr.child td:first-child {
    padding-left: var(--space-6);
  }

  .text {
    min-width: 14rem;
  }

  .summary {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .badge {
    display: inline-block;
    margin-left: var(--space-1);
    padding: 0 var(--space-2);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-normal);
  }

  .problem {
    display: block;
    color: var(--color-danger);
  }

  .lang {
    display: inline-block;
    margin: 0 var(--space-1) var(--space-1) 0;
    padding: 0 var(--space-1);
    border: var(--border-width) solid var(--color-border);
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
  }

  .lang.missing {
    border-color: var(--color-danger);
    color: var(--color-danger);
  }

  .row-actions {
    white-space: nowrap;
  }

  .row-actions > * + * {
    margin-left: var(--space-3);
  }

  .link {
    padding: 0;
    border: 0;
    background: none;
    color: var(--color-primary);
    font: inherit;
    text-decoration: underline;
    cursor: pointer;
  }

  .danger h2 {
    color: var(--color-danger);
  }
</style>
