<!-- Form fields of a group (shared material). Its questions are edited one by one. -->
<script lang="ts">
  import Field from '../components/Field.svelte';
  import TextArea from '../components/TextArea.svelte';
  import TextField from '../components/TextField.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import { SECTIONS, type MediaFile, type Section } from '../repository';
  import LangMapEditor from './LangMapEditor.svelte';
  import MediaPicker from './MediaPicker.svelte';
  import { LEVELS, type GroupForm } from './model';

  interface Props {
    form: GroupForm;
    inherited: { section: string; level: string };
    defaultLanguage: string;
    languages: string[];
    media: MediaFile[];
    onmedia: () => void;
  }

  let { form = $bindable(), inherited, defaultLanguage, languages, media, onmedia }: Props = $props();

  const sectionName = (s: string) => ((SECTIONS as readonly string[]).includes(s) ? i18n.t(`section.${s as Section}`) : s);
  const inheritLabel = (v: string) => (v ? i18n.t('admin.inherit', { value: v }) : i18n.t('admin.notSet'));
</script>

<div class="fields">
  <p class="hint">{i18n.t('admin.g.intro')}</p>
  <div class="row">
    <Field label={i18n.t('admin.q.section')}>
      {#snippet children(fid, describedby)}
        <select id={fid} class="control" bind:value={form.section} aria-describedby={describedby}>
          <option value="">{inheritLabel(sectionName(inherited.section))}</option>
          {#each SECTIONS as s (s)}
            <option value={s}>{i18n.t(`section.${s}`)}</option>
          {/each}
        </select>
      {/snippet}
    </Field>
    <Field label={i18n.t('admin.q.level')}>
      {#snippet children(fid, describedby)}
        <select id={fid} class="control" bind:value={form.level} aria-describedby={describedby}>
          <option value="">{inheritLabel(inherited.level)}</option>
          {#each LEVELS as l (l)}
            <option value={l}>{l}</option>
          {/each}
        </select>
      {/snippet}
    </Field>
  </div>

  <div>
    <TextArea label={i18n.t('admin.g.text')} bind:value={form.text} lang="ja" rows={6} hint={i18n.t('admin.g.textHint')} />
    {#if form.text.includes('[')}
      <p class="preview" lang="ja"><Furigana text={form.text} show /></p>
    {/if}
  </div>

  <MediaPicker label={i18n.t('admin.q.image')} kind="image" bind:value={form.imageFile} files={media} onuploaded={onmedia} />
  {#if form.imageFile}
    <LangMapEditor legend={i18n.t('admin.q.alt')} bind:rows={form.imageAlt} {defaultLanguage} {languages} multiline={false} />
  {/if}
  <MediaPicker label={i18n.t('admin.q.audio')} kind="audio" bind:value={form.audioFile} files={media} onuploaded={onmedia} />
  {#if form.audioFile}
    <TextArea label={i18n.t('admin.q.transcript')} bind:value={form.transcript} lang="ja" rows={4} />
  {/if}
  <TextField label={i18n.t('admin.q.tags')} bind:value={form.tags} hint={i18n.t('admin.g.tagsHint')} />
</div>

<style>
  .fields {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
  }

  .row {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
    gap: var(--space-4);
  }

  .hint {
    margin: 0;
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .preview {
    margin: var(--space-1) 0 0;
    white-space: pre-line;
  }
</style>
