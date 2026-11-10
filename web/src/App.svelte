<script lang="ts">
  import AppShell from './lib/components/AppShell.svelte';
  import FuriganaToggle from './lib/components/FuriganaToggle.svelte';
  import LanguageSwitcher from './lib/components/LanguageSwitcher.svelte';
  import ThemeSwitcher from './lib/components/ThemeSwitcher.svelte';
  import { furiganaPreference } from './lib/furigana/preference.svelte';
  import { i18n } from './lib/i18n/i18n.svelte';
  import { setRepository, type Repository, type Settings } from './lib/repository';
  import { applyTheme } from './lib/theme/theme';
  import { router } from './lib/router/router.svelte';
  import Home from './pages/Home.svelte';
  import Library from './pages/Library.svelte';
  import Sprint from './pages/Sprint.svelte';

  interface Props {
    repository: Repository;
    initialSettings: Settings;
  }

  let { repository, initialSettings }: Props = $props();

  // Both props are provided once at startup and never change.
  // svelte-ignore state_referenced_locally
  setRepository(repository);
  // svelte-ignore state_referenced_locally
  let settings = $state<Settings>({ ...initialSettings });

  $effect(() => {
    i18n.locale = settings.language;
    document.documentElement.lang = settings.language;
    document.title = i18n.t('app.title');
  });

  $effect(() => {
    applyTheme(settings.theme);
  });

  $effect(() => {
    furiganaPreference.show = settings.furigana;
  });

  function update(patch: Partial<Settings>) {
    settings = { ...settings, ...patch };
    void repository.saveSettings(settings);
  }
</script>

<AppShell route={router.route}>
  {#snippet actions()}
    <FuriganaToggle value={settings.furigana} onchange={(furigana) => update({ furigana })} />
    <ThemeSwitcher value={settings.theme} onchange={(theme) => update({ theme })} />
    <LanguageSwitcher value={settings.language} onchange={(language) => update({ language })} />
  {/snippet}
  {#if router.route === 'sprint'}
    <Sprint {settings} onsettings={update} />
  {:else if router.route === 'library'}
    <Library />
  {:else}
    <Home />
  {/if}
</AppShell>
