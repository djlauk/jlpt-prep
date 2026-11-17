<!-- Edit or create a question or a group. -->
<script lang="ts">
  import { errorInfo, type ErrorInfo } from '../../lib/admin/errors';
  import { flash } from '../../lib/admin/flash.svelte';
  import GroupFields from '../../lib/admin/GroupFields.svelte';
  import {
    emptyGroup,
    emptyQuestion,
    groupFromRaw,
    groupToRaw,
    questionFromRaw,
    questionToRaw,
    setLanguages,
    type GroupForm,
    type QuestionForm,
  } from '../../lib/admin/model';
  import ProblemList from '../../lib/admin/ProblemList.svelte';
  import QuestionFields from '../../lib/admin/QuestionFields.svelte';
  import { adminHref, type AdminView } from '../../lib/admin/view';
  import Button from '../../lib/components/Button.svelte';
  import Furigana from '../../lib/furigana/Furigana.svelte';
  import { i18n, message, type Message } from '../../lib/i18n/i18n.svelte';
  import { getRepository, type MediaFile, type RawGroup, type RawItem, type RawSet } from '../../lib/repository';
  import { router } from '../../lib/router/router.svelte';

  interface Props {
    view: Exclude<AdminView, { kind: 'invalid' | 'set' }>;
  }

  let { view }: Props = $props();
  const repository = getRepository();
  // svelte-ignore state_referenced_locally
  const set = view.set;

  /** What is edited, found in the loaded file. */
  type Target =
    | { kind: 'question'; item: RawItem | null; group: RawGroup | null }
    | { kind: 'group'; item: RawGroup | null };

  let raw = $state<RawSet | null>(null);
  let media = $state<MediaFile[]>([]);
  let target = $state<Target | null>(null);
  let loadError = $state<Message | null>(null);
  let question = $state<QuestionForm>(emptyQuestion());
  let group = $state<GroupForm>(emptyGroup());
  let error = $state<ErrorInfo | null>(null);
  let badAlternatives = $state<number[]>([]);
  let busy = $state(false);

  const header = $derived(raw?.header ?? {});
  const str = (v: unknown) => (typeof v === 'string' ? v : '');
  const defaultLanguage = $derived(str(header['default_language']));
  const languages = $derived(raw ? setLanguages(raw) : []);
  const inherited = $derived({ section: str(header['section']), level: str(header['level']) });
  const unknown = $derived(target?.kind === 'group' ? group.unknown : question.unknown);

  const title = $derived.by(() => {
    if (!target) return '';
    if (target.kind === 'group') return i18n.t(target.item ? 'admin.title.editGroup' : 'admin.title.newGroup');
    if (target.item) return i18n.t('admin.title.editQuestion');
    return i18n.t(target.group ? 'admin.title.newGroupQuestion' : 'admin.title.newQuestion');
  });

  function find(rs: RawSet): Target | null {
    if (view.kind === 'new-group') return { kind: 'group', item: null };
    if (view.kind === 'new-question') {
      if (view.groupId === null) return { kind: 'question', item: null, group: null };
      const g = rs.groups.find((x) => x.id === view.groupId);
      return g ? { kind: 'question', item: null, group: g } : null;
    }
    const q = rs.questions.find((x) => x.id === view.id);
    if (q) return { kind: 'question', item: q, group: null };
    for (const g of rs.groups) {
      if (g.id === view.id) return { kind: 'group', item: g };
      const gq = g.questions.find((x) => x.id === view.id);
      if (gq) return { kind: 'question', item: gq, group: g };
    }
    return null;
  }

  async function loadMedia() {
    media = await repository.listMedia().then(
      (l) => l.files,
      () => media,
    );
  }

  async function load(keepForm: boolean) {
    try {
      const [rs] = await Promise.all([repository.getRawSet(set), loadMedia()]);
      raw = rs;
      const t = find(rs);
      target = t;
      loadError = t ? null : message('admin.error.notFound');
      if (t && !keepForm) {
        if (t.kind === 'group') group = t.item ? groupFromRaw(t.item.data) : emptyGroup();
        else question = t.item ? questionFromRaw(t.item.data) : emptyQuestion();
        if (t.kind === 'group' && !t.item) question = emptyQuestion();
      }
    } catch (err) {
      loadError = errorInfo(err).message;
    }
  }

  $effect(() => {
    void load(false);
  });

  async function save(e?: SubmitEvent) {
    e?.preventDefault();
    if (!raw || !target) return;
    error = null;
    badAlternatives = [];
    const inGroup = target.kind === 'group' || target.group !== null;
    const q = questionToRaw(question, inGroup);
    if (target.kind === 'question' || !target.item) {
      badAlternatives = q.badAlternatives;
      if (badAlternatives.length > 0) {
        error = { message: message('admin.error.alternatives'), problems: [], stale: false };
        return;
      }
    }
    busy = true;
    try {
      const rev = raw.revision;
      if (target.kind === 'group') {
        if (target.item) await repository.updateItem(set, rev, target.item.id, groupToRaw(group));
        else await repository.addGroup(set, rev, { ...groupToRaw(group), questions: [q.data] });
      } else if (target.item) {
        await repository.updateItem(set, rev, target.item.id, q.data);
      } else {
        await repository.addQuestion(set, rev, q.data, target.group?.id);
      }
      flash.message = message('admin.saved');
      router.go('library', set);
    } catch (err) {
      error = errorInfo(err);
    } finally {
      busy = false;
    }
  }

  /** After a conflict: take the latest file, keep the form, save again. */
  async function saveOnLatest() {
    await load(true);
    await save();
  }
</script>

<p class="crumbs">
  <a href={adminHref({ kind: 'set', set })}>{i18n.t('admin.backToSet', { name: set })}</a>
</p>

{#if loadError}
  <p role="alert">{i18n.m(loadError)}</p>
{:else if !raw || !target}
  <p aria-busy="true">{i18n.t('home.loading')}</p>
{:else if !raw.editable || (target.item && !target.item.editable)}
  <p role="alert">{i18n.t('admin.readOnly.text')}</p>
{:else}
  <h1>{title}</h1>
  {#if target.kind === 'question' && target.group}
    <p class="muted">
      {i18n.t('admin.inGroup')}
      <a href={adminHref({ kind: 'edit', set, id: target.group.id })}>{target.group.id}</a>
    </p>
  {/if}

  {#if target.item && target.item.problems.length > 0}
    <section class="card notice">
      <h2>{i18n.t('admin.itemProblems')}</h2>
      <ProblemList problems={target.item.problems} />
    </section>
  {/if}

  {#if unknown.length > 0}
    <p class="card notice">{i18n.t('admin.unknownFields', { fields: unknown.join(', ') })}</p>
  {/if}

  <form onsubmit={save}>
    {#if target.kind === 'group'}
      <section class="card">
        <GroupFields bind:form={group} {inherited} {defaultLanguage} {languages} {media} onmedia={loadMedia} />
      </section>
      {#if target.item}
        <section class="card">
          <h2>{i18n.t('admin.g.questions', { count: target.item.questions.length })}</h2>
          <ul class="questions">
            {#each target.item.questions as gq (gq.id + gq.line)}
              <li>
                <span lang="ja"><Furigana text={str(gq.data['prompt']) || '—'} /></span>
                {#if gq.editable}<a href={adminHref({ kind: 'edit', set, id: gq.id })}>{i18n.t('admin.edit')}</a>{/if}
              </li>
            {/each}
          </ul>
          <a href={adminHref({ kind: 'new-question', set, groupId: target.item.id })}>{i18n.t('admin.addToGroup')}</a>
        </section>
      {:else}
        <section class="card">
          <h2>{i18n.t('admin.g.firstQuestion')}</h2>
          <QuestionFields bind:form={question} inGroup={true} {inherited} {defaultLanguage} {languages} {media} onmedia={loadMedia} />
        </section>
      {/if}
    {:else}
      <section class="card">
        <QuestionFields bind:form={question} inGroup={target.group !== null} {inherited} {defaultLanguage} {languages} {media} onmedia={loadMedia} />
      </section>
    {/if}

    {#if error}
      <section class="card notice" role="alert">
        <p>{i18n.m(error.message)}</p>
        {#if error.problems.length > 0}<ProblemList problems={error.problems} />{/if}
        {#if badAlternatives.length > 0}
          <p>{i18n.t('admin.error.alternativeRows', { rows: badAlternatives.map((i) => i + 1).join(', ') })}</p>
        {/if}
        {#if error.stale}
          <div class="actions">
            <Button onclick={saveOnLatest} disabled={busy}>{i18n.t('admin.saveOnLatest')}</Button>
            <Button variant="secondary" onclick={() => load(false)}>{i18n.t('admin.discard')}</Button>
          </div>
        {/if}
      </section>
    {/if}

    <div class="actions">
      <Button type="submit" disabled={busy}>{busy ? i18n.t('admin.saving') : i18n.t('admin.save')}</Button>
      <a href={adminHref({ kind: 'set', set })}>{i18n.t('admin.cancel')}</a>
    </div>
  </form>
{/if}

<style>
  .crumbs {
    margin-top: 0;
    font-size: var(--font-size-sm);
  }

  h1 {
    margin-top: 0;
    font-size: var(--font-size-xl);
  }

  .muted {
    color: var(--color-text-muted);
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

  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-4);
    margin-top: var(--space-6);
  }

  .questions {
    padding-left: var(--space-6);
  }

  .questions li {
    margin-bottom: var(--space-2);
  }

  .questions a {
    margin-left: var(--space-3);
  }
</style>
