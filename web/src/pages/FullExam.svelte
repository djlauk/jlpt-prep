<script lang="ts">
  import FullExamResult from './full-exam/FullExamResult.svelte';
  import FullExamRun from './full-exam/FullExamRun.svelte';
  import FullExamSetup from './full-exam/FullExamSetup.svelte';
  import { fullExam } from './full-exam/state.svelte';

  const phase = $derived(fullExam.flow.phase);
</script>

{#if phase.kind === 'run' && fullExam.run}
  {#key fullExam.run}
    <FullExamRun run={fullExam.run} />
  {/key}
{:else if phase.kind === 'result' && fullExam.run}
  <FullExamResult exam={fullExam.run.exam} session={phase.session} save={phase.save} />
{:else}
  <FullExamSetup />
{/if}
