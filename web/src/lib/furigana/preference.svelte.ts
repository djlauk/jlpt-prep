/** Global furigana toggle. App syncs it from the settings. */
class FuriganaPreference {
  show = $state(true);
}

export const furiganaPreference = new FuriganaPreference();
