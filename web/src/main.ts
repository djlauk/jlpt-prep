import { mount } from 'svelte';
import './styles/fonts.css';
import './styles/tokens.css';
import './styles/base.css';
import App from './App.svelte';
import { furiganaPreference } from './lib/furigana/preference.svelte';
import { i18n } from './lib/i18n/i18n.svelte';
import { createRepository } from './lib/repository';
import { router } from './lib/router/router.svelte';
import { applyTheme } from './lib/theme/theme';

const target = document.getElementById('app');
if (!target) throw new Error('#app not found');

const repository = createRepository();
const initialSettings = await repository.getSettings();

// Apply before mounting to avoid a flash of the wrong theme or language.
applyTheme(initialSettings.theme);
furiganaPreference.show = initialSettings.furigana;
i18n.locale = initialSettings.language;
document.documentElement.lang = initialSettings.language;
router.start(); // for the app's lifetime

export default mount(App, { target, props: { repository, initialSettings } });
