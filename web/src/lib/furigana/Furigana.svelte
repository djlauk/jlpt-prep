<!--
  Renders text with furigana notation as <ruby>. No {@html}: text is never
  interpreted as markup. Ruby elements carry lang="ja"; the caller sets
  lang on the surrounding element for the rest of the text.
-->
<script lang="ts">
  import { parseFurigana } from './parse';

  interface Props {
    text: string;
    /** false shows the base text without readings. */
    show?: boolean;
  }

  let { text, show = true }: Props = $props();

  const segments = $derived(parseFurigana(text));
</script>

{#each segments as seg, i (i)}{#if seg.kind === 'text'}{seg.text}{:else if show}<ruby lang="ja"
      >{seg.base}<rp>(</rp><rt>{seg.reading}</rt><rp>)</rp></ruby
    >{:else}{seg.base}{/if}{/each}
