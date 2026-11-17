<!--
  Weekly share correct as bars. The SVG is decoration; the same values are
  in a visually hidden table for screen readers.
-->
<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import { percent, shortDate } from './format';
  import { rate, type Week } from './stats';

  interface Props {
    weeks: Week[];
    /** Accessible name, e.g. "Grammar: weekly trend". */
    label: string;
  }

  let { weeks, label }: Props = $props();

  const W = 18; // bar slot
  const H = 48; // drawing height
  const width = $derived(weeks.length * W);
</script>

<div class="trend">
  <svg viewBox="0 0 {width} {H + 2}" width="100%" height="64" preserveAspectRatio="none" aria-hidden="true" focusable="false">
    <line class="base" x1="0" x2={width} y1={H} y2={H} />
    {#each weeks as w, i (w.start.getTime())}
      {@const r = rate(w.tally)}
      {#if r !== null}
        <rect class="bar" x={i * W + 3} y={H - Math.max(1, r * H)} width={W - 6} height={Math.max(1, r * H)} rx="1" />
      {:else if w.tally.total > 0}
        <!-- some answers, not enough for a rate -->
        <rect class="few" x={i * W + 3} y={H - 4} width={W - 6} height="4" rx="1" />
      {/if}
    {/each}
  </svg>
  <div class="axis" aria-hidden="true">
    <span>{weeks[0] ? shortDate(weeks[0].start) : ''}</span>
    <span>{i18n.t('progress.trend.thisWeek')}</span>
  </div>
  <table class="visually-hidden">
    <caption>{label}</caption>
    <thead>
      <tr>
        <th scope="col">{i18n.t('progress.trend.week')}</th>
        <th scope="col">{i18n.t('progress.trend.rate')}</th>
        <th scope="col">{i18n.t('progress.trend.answers')}</th>
      </tr>
    </thead>
    <tbody>
      {#each weeks as w (w.start.getTime())}
        <tr>
          <td>{shortDate(w.start)}</td>
          <td>{percent(w.tally) ?? i18n.t('progress.notEnough')}</td>
          <td>{w.tally.total}</td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  .trend {
    margin: 0;
  }

  svg {
    display: block;
  }

  .base {
    stroke: var(--color-border);
    stroke-width: 1;
    vector-effect: non-scaling-stroke;
  }

  .bar {
    fill: var(--color-primary);
  }

  .few {
    fill: var(--color-border);
  }

  .axis {
    display: flex;
    justify-content: space-between;
    color: var(--color-text-muted);
    font-size: var(--font-size-sm);
  }
</style>
