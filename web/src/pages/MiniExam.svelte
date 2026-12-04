<script lang="ts">
  import type { Settings } from '../lib/repository';
  import SessionRun from '../lib/sprint/SessionRun.svelte';
  import MiniExamResult from './mini-exam/MiniExamResult.svelte';
  import MiniExamSetup from './mini-exam/MiniExamSetup.svelte';
  import { miniExam } from './mini-exam/state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();
</script>

{#if miniExam.phase.kind === 'run'}
  {#key miniExam.phase.session}
    <SessionRun session={miniExam.phase.session} flow={miniExam} />
  {/key}
{:else if miniExam.phase.kind === 'result'}
  <MiniExamResult session={miniExam.phase.session} save={miniExam.phase.save} />
{:else}
  <MiniExamSetup {settings} {onsettings} />
{/if}
