<script lang="ts">
  import type { Settings } from '../lib/repository';
  import ConjugationResult from './conjugation/ConjugationResult.svelte';
  import ConjugationRun from './conjugation/ConjugationRun.svelte';
  import ConjugationSetup from './conjugation/ConjugationSetup.svelte';
  import { drillFlow } from './conjugation/state.svelte';

  interface Props {
    settings: Settings;
    onsettings: (patch: Partial<Settings>) => void;
  }

  let { settings, onsettings }: Props = $props();
</script>

{#if drillFlow.phase.kind === 'run'}
  {#key drillFlow.phase.drill}
    <ConjugationRun drill={drillFlow.phase.drill} />
  {/key}
{:else if drillFlow.phase.kind === 'result'}
  <ConjugationResult drill={drillFlow.phase.drill} save={drillFlow.phase.save} />
{:else}
  <ConjugationSetup {settings} {onsettings} />
{/if}
