<script lang="ts">
  import { i18n } from '../i18n/i18n.svelte';
  import { THEME_PREFERENCES, type ThemePreference } from '../theme/theme';
  import Select from './Select.svelte';

  interface Props {
    value: ThemePreference;
    onchange: (value: ThemePreference) => void;
  }

  let { value, onchange }: Props = $props();

  const options = $derived(THEME_PREFERENCES.map((p) => ({ value: p, label: i18n.t(`theme.${p}`) })));
</script>

<Select label={i18n.t('theme.label')} {value} {options} {onchange} />
