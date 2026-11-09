<script lang="ts">
  import { i18n, LOCALES, type Locale } from '../i18n/i18n.svelte';
  import Select from './Select.svelte';

  interface Props {
    value: Locale;
    onchange: (value: Locale) => void;
  }

  let { value, onchange }: Props = $props();

  // Language names in their own language, tagged with lang for screen readers.
  const options = $derived(LOCALES.map((l) => ({ value: l, label: i18n.t(`language.${l}`), lang: l })));
</script>

<Select label={i18n.t('language.label')} {value} {options} {onchange} />
