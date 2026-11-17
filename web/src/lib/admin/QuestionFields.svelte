<!-- Form fields of one question (choice or ordering). -->
<script lang="ts">
  import Button from '../components/Button.svelte';
  import Field from '../components/Field.svelte';
  import TextArea from '../components/TextArea.svelte';
  import TextField from '../components/TextField.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import { SECTIONS, type MediaFile, type Section } from '../repository';
  import LangMapEditor from './LangMapEditor.svelte';
  import MediaPicker from './MediaPicker.svelte';
  import { LEVELS, parseAlternative, type QuestionForm } from './model';

  interface Props {
    form: QuestionForm;
    /** Questions in a group take section and level from the group. */
    inGroup: boolean;
    /** Defaults that apply when section or level are left empty. */
    inherited: { section: string; level: string };
    defaultLanguage: string;
    languages: string[];
    media: MediaFile[];
    onmedia: () => void;
  }

  let { form = $bindable(), inGroup, inherited, defaultLanguage, languages, media, onmedia }: Props = $props();
  const id = $props.id();

  const tokenCount = $derived(form.tokens.filter((t) => t.trim() !== '').length);

  function move<T>(list: T[], i: number, by: number): T[] {
    const j = i + by;
    if (j < 0 || j >= list.length) return list;
    const out = [...list];
    [out[i], out[j]] = [out[j] as T, out[i] as T];
    return out;
  }

  function removeOption(i: number) {
    form.options = form.options.filter((_, j) => j !== i);
    if (form.answer === i + 1) form.answer = 0;
    else if (form.answer > i + 1) form.answer -= 1;
  }

  function moveOption(i: number, by: number) {
    const j = i + by;
    if (j < 0 || j >= form.options.length) return;
    form.options = move(form.options, i, by);
    if (form.answer === i + 1) form.answer = j + 1;
    else if (form.answer === j + 1) form.answer = i + 1;
  }

  function altPreview(text: string): string | null {
    const tokens = form.tokens.filter((t) => t.trim() !== '');
    const nums = parseAlternative(text, tokens.length);
    return nums ? form.before + nums.map((n) => tokens[n - 1]).join('') + form.after : null;
  }

  const sectionName = (s: string) => ((SECTIONS as readonly string[]).includes(s) ? i18n.t(`section.${s as Section}`) : s);
  const inheritLabel = (v: string) => (v ? i18n.t('admin.inherit', { value: v }) : i18n.t('admin.notSet'));
</script>

<div class="fields">
  {#if !inGroup}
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
  {/if}

  <fieldset class="format">
    <legend>{i18n.t('admin.q.format')}</legend>
    <label><input type="radio" name="{id}-format" value="choice" bind:group={form.format} /> {i18n.t('admin.q.choice')}</label>
    <label><input type="radio" name="{id}-format" value="ordering" bind:group={form.format} /> {i18n.t('admin.q.ordering')}</label>
  </fieldset>

  <div>
    <TextArea label={i18n.t('admin.q.prompt')} bind:value={form.prompt} lang="ja" rows={2} hint={i18n.t(form.format === 'ordering' ? 'admin.q.promptOrderingHint' : 'admin.q.promptHint')} />
    {#if form.prompt.includes('[')}
      <p class="preview" lang="ja"><Furigana text={form.prompt} show /></p>
    {/if}
  </div>

  {#if form.format === 'choice'}
    <fieldset class="list">
      <legend>{i18n.t('admin.q.options')}</legend>
      <p class="hint">{i18n.t('admin.q.optionsHint')}</p>
      {#each form.options, i (i)}
        <div class="item">
          <label class="answer">
            <input type="radio" name="{id}-answer" value={i + 1} bind:group={form.answer} />
            <span class="visually-hidden">{i18n.t('admin.q.correct', { n: i + 1 })}</span>
          </label>
          <input class="control" bind:value={form.options[i]} lang="ja" aria-label={i18n.t('admin.q.option', { n: i + 1 })} />
          <div class="buttons">
            <Button variant="secondary" disabled={i === 0} onclick={() => moveOption(i, -1)} aria-label={i18n.t('admin.moveUp')}>↑</Button>
            <Button variant="secondary" disabled={i === form.options.length - 1} onclick={() => moveOption(i, 1)} aria-label={i18n.t('admin.moveDown')}>↓</Button>
            <Button variant="secondary" onclick={() => removeOption(i)} aria-label={i18n.t('admin.q.removeOption', { n: i + 1 })}>✕</Button>
          </div>
        </div>
      {/each}
      {#if form.options.length < 4}
        <div><Button variant="secondary" onclick={() => (form.options = [...form.options, ''])}>{i18n.t('admin.q.addOption')}</Button></div>
      {/if}
    </fieldset>

    <Field label={i18n.t('admin.q.shuffle')}>
      {#snippet children(fid, describedby)}
        <select id={fid} class="control narrow" bind:value={form.shuffle} aria-describedby={describedby}>
          <option value="default">{i18n.t('admin.q.shuffleDefault')}</option>
          <option value="on">{i18n.t('admin.q.shuffleOn')}</option>
          <option value="off">{i18n.t('admin.q.shuffleOff')}</option>
        </select>
      {/snippet}
    </Field>
  {:else}
    <TextField label={i18n.t('admin.q.before')} bind:value={form.before} lang="ja" />
    <fieldset class="list">
      <legend>{i18n.t('admin.q.tokens')}</legend>
      <p class="hint">{i18n.t('admin.q.tokensHint')}</p>
      {#each form.tokens, i (i)}
        <div class="item">
          <span class="num">{i + 1}</span>
          <input class="control" bind:value={form.tokens[i]} lang="ja" aria-label={i18n.t('admin.q.token', { n: i + 1 })} />
          <div class="buttons">
            <Button variant="secondary" disabled={i === 0} onclick={() => (form.tokens = move(form.tokens, i, -1))} aria-label={i18n.t('admin.moveUp')}>↑</Button>
            <Button variant="secondary" disabled={i === form.tokens.length - 1} onclick={() => (form.tokens = move(form.tokens, i, 1))} aria-label={i18n.t('admin.moveDown')}>↓</Button>
            <Button variant="secondary" onclick={() => (form.tokens = form.tokens.filter((__, j) => j !== i))} aria-label={i18n.t('admin.q.removeToken', { n: i + 1 })}>✕</Button>
          </div>
        </div>
      {/each}
      {#if form.tokens.length < 8}
        <div><Button variant="secondary" onclick={() => (form.tokens = [...form.tokens, ''])}>{i18n.t('admin.q.addToken')}</Button></div>
      {/if}
    </fieldset>
    <TextField label={i18n.t('admin.q.after')} bind:value={form.after} lang="ja" />
    <p class="preview" lang="ja">
      <span class="label">{i18n.t('admin.q.sentence')}</span>
      <Furigana text={form.before + form.tokens.join('') + form.after} show />
    </p>

    <fieldset class="list">
      <legend>{i18n.t('admin.q.alternatives')}</legend>
      <p class="hint">{i18n.t('admin.q.alternativesHint', { count: tokenCount })}</p>
      {#each form.alternatives as alt, i (i)}
        {@const preview = altPreview(alt)}
        <div class="item">
          <input
            class="control"
            bind:value={form.alternatives[i]}
            inputmode="numeric"
            aria-label={i18n.t('admin.q.alternative', { n: i + 1 })}
            aria-invalid={alt.trim() !== '' && preview === null}
          />
          <span class="alt-preview" lang="ja">
            {#if preview !== null}<Furigana text={preview} show />{:else if alt.trim() !== ''}<span class="bad" lang={i18n.locale}>{i18n.t('admin.q.alternativeBad')}</span>{/if}
          </span>
          <Button variant="secondary" onclick={() => (form.alternatives = form.alternatives.filter((__, j) => j !== i))} aria-label={i18n.t('admin.q.removeAlternative', { n: i + 1 })}>✕</Button>
        </div>
      {/each}
      <div><Button variant="secondary" onclick={() => (form.alternatives = [...form.alternatives, ''])}>{i18n.t('admin.q.addAlternative')}</Button></div>
    </fieldset>
  {/if}

  <details open={form.imageFile !== '' || form.audioFile !== ''}>
    <summary>{i18n.t('admin.q.media')}</summary>
    <div class="fields">
      <MediaPicker label={i18n.t('admin.q.image')} kind="image" bind:value={form.imageFile} files={media} onuploaded={onmedia} />
      {#if form.imageFile}
        <LangMapEditor legend={i18n.t('admin.q.alt')} bind:rows={form.imageAlt} {defaultLanguage} {languages} multiline={false} />
      {/if}
      <MediaPicker label={i18n.t('admin.q.audio')} kind="audio" bind:value={form.audioFile} files={media} onuploaded={onmedia} />
      {#if form.audioFile}
        <TextArea label={i18n.t('admin.q.transcript')} bind:value={form.transcript} lang="ja" rows={4} />
      {/if}
    </div>
  </details>

  <LangMapEditor legend={i18n.t('admin.q.explanation')} bind:rows={form.explanation} {defaultLanguage} {languages} />
  <TextField label={i18n.t('admin.q.tags')} bind:value={form.tags} hint={i18n.t('admin.q.tagsHint')} />
  <TextField label={i18n.t('admin.q.reference')} bind:value={form.reference} hint={i18n.t('admin.q.referenceHint')} />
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

  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
    min-width: 0;
  }

  legend {
    margin-bottom: var(--space-1);
    font-weight: var(--font-weight-bold);
    font-size: var(--font-size-sm);
  }

  .format {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-6);
  }

  .format legend {
    width: 100%;
  }

  .list {
    display: grid;
    gap: var(--space-2);
  }

  .item {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: var(--space-2);
    align-items: center;
  }

  .buttons {
    display: flex;
    gap: var(--space-1);
  }

  .buttons :global(.button) {
    min-height: 2.25rem;
    padding: var(--space-1) var(--space-2);
  }

  .answer input {
    width: 1.125rem;
    height: 1.125rem;
    accent-color: var(--color-success);
  }

  .num {
    min-width: 1.5rem;
    color: var(--color-text-muted);
    text-align: right;
  }

  .narrow {
    max-width: 20rem;
  }

  .hint {
    margin: 0;
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .preview {
    margin: var(--space-1) 0 0;
    font-size: var(--font-size-lg);
  }

  .preview .label {
    margin-right: var(--space-2);
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }

  .alt-preview {
    min-width: 8rem;
  }

  .bad {
    color: var(--color-danger);
    font-size: var(--font-size-sm);
  }

  details summary {
    cursor: pointer;
    font-weight: var(--font-weight-bold);
  }

  details[open] summary {
    margin-bottom: var(--space-3);
  }
</style>
