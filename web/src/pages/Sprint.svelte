<script lang="ts">
  import type { Settings } from '../lib/repository';
  import SprintResult from './sprint/SprintResult.svelte';
  import SprintRun from './sprint/SprintRun.svelte';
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
    <SprintRun session={sprint.phase.session} />
  {/key}
{:else if sprint.phase.kind === 'result'}
  <SprintResult session={sprint.phase.session} save={sprint.phase.save} />
{:else}
  <SprintSetup {settings} {onsettings} />
{/if}
