<!--
  Audio player. Without playsLeft (drill) plays are unlimited. With it, a
  play from the beginning asks onplaystart first; pause and resume are free.
  The page calls toggle() and restart() for the Space and R shortcuts via
  bind:this.
-->
<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import { playerControls, startsPlay } from '../session/audio';
  import Button from './Button.svelte';
  import Kbd from './Kbd.svelte';

  interface Props {
    src: string;
    /** Plays left; null or missing: unlimited. */
    playsLeft?: number | null;
    /** Called before a play from the beginning. False: no play left. */
    onplaystart?: () => boolean;
  }

  let { src, playsLeft = null, onplaystart = () => true }: Props = $props();

  let audio = $state<HTMLAudioElement>();
  let paused = $state(true);
  let ended = $state(false);
  let currentTime = $state(0);
  let duration = $state(0);
  let failed = $state(false);

  $effect(() => {
    void src; // a new file resets the error state
    failed = false;
  });

  const playerState = $derived({ paused, ended, atStart: currentTime === 0 });
  const controls = $derived(playerControls(playsLeft, playerState));

  function play() {
    void audio?.play().catch(() => (failed = true));
  }

  export function toggle() {
    if (!audio) return;
    if (!audio.paused) {
      audio.pause();
      return;
    }
    const state = { paused: true, ended: audio.ended, atStart: audio.currentTime === 0 };
    if (startsPlay('toggle', state) && !onplaystart()) return;
    play();
  }

  export function restart() {
    if (!audio || !onplaystart()) return;
    audio.currentTime = 0;
    play();
  }

  function format(s: number): string {
    if (!Number.isFinite(s)) return '0:00';
    const total = Math.floor(s);
    return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
  }

  const counter = $derived(
    playsLeft === null
      ? ''
      : playsLeft === 0
        ? i18n.t('audio.playsLeft.none')
        : playsLeft === 1
          ? i18n.t('audio.playsLeft.one')
          : i18n.t('audio.playsLeft.other', { count: playsLeft }),
  );
</script>

<div class="player" role="group" aria-label={i18n.t('audio.label')}>
  <audio
    bind:this={audio}
    {src}
    preload="metadata"
    bind:paused
    bind:ended
    bind:currentTime
    bind:duration
    onerror={() => (failed = true)}
  ></audio>
  <Button variant="secondary" onclick={toggle} aria-keyshortcuts="Space" disabled={failed || !controls.toggle}>
    {paused ? i18n.t('audio.play') : i18n.t('audio.pause')}
    <Kbd key="Space" />
  </Button>
  <Button variant="secondary" onclick={restart} aria-keyshortcuts="R" disabled={failed || !controls.restart}>
    {i18n.t('audio.restart')}
    <Kbd key="R" />
  </Button>
  <span class="time" aria-hidden="true">{format(currentTime)} / {format(duration)}</span>
  {#if counter}
    <span class={['plays', playsLeft === 0 && 'none']} role="status">{counter}</span>
  {/if}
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

  .plays {
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-bold);
  }

  .plays.none {
    color: var(--color-text-muted);
  }

  .error {
    width: 100%;
    margin: 0;
    color: var(--color-danger);
  }
</style>
