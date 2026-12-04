<script lang="ts">
  import type { Settings } from '../lib/repository';
  import SprintResult from './sprint/SprintResult.svelte';
  import SessionRun from '../lib/sprint/SessionRun.svelte';
  import SprintSetup from './sprint/SprintSetup.svelte';
  import { sprint } from './sprint/state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();
</script>

{#if sprint.phase.kind === 'run'}
  {#key sprint.phase.session}
    <SessionRun session={sprint.phase.session} flow={sprint} />
  {/key}
{:else if sprint.phase.kind === 'result'}
  <SprintResult session={sprint.phase.session} save={sprint.phase.save} />
{:else}
  <SprintSetup {settings} {onsettings} />
{/if}
