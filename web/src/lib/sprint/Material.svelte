<!--
  Shared material of a group or a question: text, image, audio. The
  transcript appears once the answer is revealed.
-->
<script lang="ts">
  import AudioPlayer from '../components/AudioPlayer.svelte';
  import Furigana from '../furigana/Furigana.svelte';
  import { i18n } from '../i18n/i18n.svelte';
  import { getRepository, type MediaAudio, type MediaImage } from '../repository';
  import { pickLanguage } from '../session/language';

  interface Props {
    text?: string | undefined;
    image?: MediaImage | undefined;
    audio?: MediaAudio | undefined;
    defaultLanguage: string;
    revealed: boolean;
    /** The audio player, for keyboard shortcuts. */
    player?: AudioPlayer | undefined;
    /** Audio play limit, see AudioPlayer. */
    playsLeft?: number | null;
    onplaystart?: (() => boolean) | undefined;
  }

  let { text, image, audio, defaultLanguage, revealed, player = $bindable(), playsLeft = null, onplaystart = () => true }: Props = $props();

  const repository = getRepository();
  const alt = $derived(pickLanguage(image?.alt, i18n.locale, defaultLanguage));
</script>

{#if text}
  <div class="text" lang="ja"><Furigana {text} /></div>
{/if}
{#if image}
  <figure>
    <img src={repository.mediaUrl(image.file)} alt={alt?.text ?? ''} lang={alt?.lang} />
  </figure>
{/if}
{#if audio}
  {#key audio.file}
    <AudioPlayer bind:this={player} src={repository.mediaUrl(audio.file)} {playsLeft} {onplaystart} />
  {/key}
  {#if revealed && audio.transcript}
    <details class="transcript" open>
      <summary>{i18n.t('sprint.transcript')}</summary>
      <div lang="ja"><Furigana text={audio.transcript} /></div>
    </details>
  {/if}
{/if}

<style>
  .text {
    white-space: pre-line;
    font-size: var(--font-size-lg);
    line-height: 2;
  }

  figure {
    margin: 0;
  }

  img {
    display: block;
    max-width: 100%;
    max-height: 22rem;
    height: auto;
    border-radius: var(--radius-md);
    background: var(--color-media-bg);
  }

  .transcript div {
    white-space: pre-line;
    line-height: 2;
  }

  summary {
    cursor: pointer;
    color: var(--color-text-muted);
  }
</style>
