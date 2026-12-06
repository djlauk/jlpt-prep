<script lang="ts">
  import AppShell from './lib/components/AppShell.svelte';
  import FuriganaToggle from './lib/components/FuriganaToggle.svelte';
  import LanguageSwitcher from './lib/components/LanguageSwitcher.svelte';
  import ThemeSwitcher from './lib/components/ThemeSwitcher.svelte';
  import { furiganaPreference } from './lib/furigana/preference.svelte';
  import { i18n } from './lib/i18n/i18n.svelte';
  import {
    RepositoryError,
    setRepository,
    type LoadProblem,
    type Repository,
    type Settings,
    type SettingsState,
  } from './lib/repository';
  import { applyTheme } from './lib/theme/theme';
  import { router } from './lib/router/router.svelte';
  import Conjugation from './pages/Conjugation.svelte';
  import Home from './pages/Home.svelte';
  import Library from './pages/Library.svelte';
  import Progress from './pages/Progress.svelte';
  import AdminRoute from './pages/admin/AdminRoute.svelte';
  import SettingsPage from './pages/Settings.svelte';
  import FullExam from './pages/FullExam.svelte';
  import MiniExam from './pages/MiniExam.svelte';
  import Sprint from './pages/Sprint.svelte';

  interface Props {
    repository: Repository;
    initialSettings: SettingsState;
  }

  let { repository, initialSettings }: Props = $props();

  // Both props are provided once at startup and never change.
  // svelte-ignore state_referenced_locally
  setRepository(repository);
  // svelte-ignore state_referenced_locally
  let settings = $state<Settings>({ ...initialSettings.settings });
  // svelte-ignore state_referenced_locally
  let settingsProblems = $state<LoadProblem[]>(initialSettings.problems);
  // Why the last save failed: the file has problems (409) or anything else.
  let saveError = $state<'none' | 'broken' | 'failed'>('none');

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

  // Changes apply at once; saving runs in the background. If it fails, the
  // change still applies for this visit and the settings page explains why.
  async function save(options: { overwrite?: boolean } = {}) {
    try {
      const state = await repository.saveSettings(settings, options);
      settingsProblems = state.problems;
      saveError = 'none';
    } catch (err) {
      saveError = err instanceof RepositoryError && err.status === 409 ? 'broken' : 'failed';
    }
  }

  function update(patch: Partial<Settings>) {
    settings = { ...settings, ...patch };
    void save();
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
  {:else if router.route === 'conjugation'}
    <Conjugation {settings} onsettings={update} />
  {:else if router.route === 'mini-exam'}
    <MiniExam {settings} onsettings={update} />
  {:else if router.route === 'full-exam'}
    <FullExam />
  {:else if router.route === 'library'}
    {#if router.params.length === 0}
      <Library />
    {:else}
      <AdminRoute params={router.params} />
    {/if}
  {:else if router.route === 'progress'}
    <Progress statsWindow={settings.statsWindow} />
  {:else if router.route === 'settings'}
    <SettingsPage
      {settings}
      problems={settingsProblems}
      {saveError}
      onchange={update}
      onoverwrite={() => void save({ overwrite: true })}
    />
  {:else}
    <Home />
  {/if}
</AppShell>
