import { mount } from 'svelte';
import './styles/fonts.css';
import './styles/tokens.css';
import './styles/base.css';
import App from './App.svelte';
import { furiganaPreference } from './lib/furigana/preference.svelte';
import { i18n } from './lib/i18n/i18n.svelte';
import { createRepository, type SettingsState } from './lib/repository';
import { DEFAULT_SETTINGS } from './lib/repository/settings-store';
import { router } from './lib/router/router.svelte';
import { applyTheme } from './lib/theme/theme';

const target = document.getElementById('app');
if (!target) throw new Error('#app not found');

const repository = createRepository();
// Without a backend the app still starts with defaults; pages report the missing backend.
const initialSettings: SettingsState = await repository
  .getSettings()
  .catch(() => ({ settings: { ...DEFAULT_SETTINGS }, exists: false, problems: [] }));
const { settings } = initialSettings;

// Apply before mounting to avoid a flash of the wrong theme or language.
applyTheme(settings.theme);
furiganaPreference.show = settings.furigana;
i18n.locale = settings.language;
document.documentElement.lang = settings.language;
router.start(); // for the app's lifetime

export default mount(App, { target, props: { repository, initialSettings } });
