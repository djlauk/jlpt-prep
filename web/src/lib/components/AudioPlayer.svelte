<!--
  Audio player with unlimited plays (drill). The page calls toggle() and
  restart() for the Space and R shortcuts via bind:this.
-->
<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import Button from './Button.svelte';
  import Kbd from './Kbd.svelte';

  interface Props {
    src: string;
  }

  let { src }: Props = $props();

  let audio = $state<HTMLAudioElement>();
  let paused = $state(true);
  let currentTime = $state(0);
  let duration = $state(0);
  let failed = $state(false);

  $effect(() => {
    void src; // a new file resets the error state
    failed = false;
  });

  export function toggle() {
    if (!audio) return;
    if (audio.paused) void audio.play().catch(() => (failed = true));
    else audio.pause();
  }

  export function restart() {
    if (!audio) return;
    audio.currentTime = 0;
    void audio.play().catch(() => (failed = true));
  }

  function format(s: number): string {
    if (!Number.isFinite(s)) return '0:00';
    const total = Math.floor(s);
    return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
  }
</script>

<div class="player" role="group" aria-label={i18n.t('audio.label')}>
  <audio
    bind:this={audio}
    {src}
    preload="metadata"
    bind:paused
    bind:currentTime
    bind:duration
    onerror={() => (failed = true)}
  ></audio>
  <Button variant="secondary" onclick={toggle} aria-keyshortcuts="Space" disabled={failed}>
    {paused ? i18n.t('audio.play') : i18n.t('audio.pause')}
    <Kbd key="Space" />
  </Button>
  <Button variant="secondary" onclick={restart} aria-keyshortcuts="R" disabled={failed}>
    {i18n.t('audio.restart')}
    <Kbd key="R" />
  </Button>
  <span class="time" aria-hidden="true">{format(currentTime)} / {format(duration)}</span>
  {#if failed}
    <p class="error" role="alert">{i18n.t('audio.error')}</p>
  {/if}
</div>

<style>
  .player {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
  }

  .time {
    color: var(--color-text-muted);
    font-family: var(--font-mono);
    font-size: var(--font-size-sm);
  }

  .error {
    width: 100%;
    margin: 0;
    color: var(--color-danger);
  }
</style>
