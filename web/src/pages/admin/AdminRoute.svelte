<!-- Admin views below #/library/<set>. -->
<script lang="ts">
  import { parseAdminView } from '../../lib/admin/view';
  import { i18n } from '../../lib/i18n/i18n.svelte';
  import { routeHref } from '../../lib/router/router.svelte';
  import ItemPage from './ItemPage.svelte';
  import SetPage from './SetPage.svelte';

  interface Props {
    params: string[];
  }

  let { params }: Props = $props();
  const view = $derived(parseAdminView(params));
</script>

{#if view.kind === 'invalid'}
  <p role="alert">{i18n.t('admin.error.notFound')}</p>
  <p><a href={routeHref('library')}>{i18n.t('admin.backToLibrary')}</a></p>
{:else if view.kind === 'set'}
  {#key view.set}<SetPage set={view.set} />{/key}
{:else}
  {#key params.join('/')}<ItemPage {view} />{/key}
{/if}
