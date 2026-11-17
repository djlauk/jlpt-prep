import type { Message } from '../i18n/i18n.svelte';

/** A one-time status message for the next admin page ("Saved."). */
export const flash = $state<{ message: Message | null }>({ message: null });

/** Returns the message and clears it. */
export function takeFlash(): Message | null {
  const m = flash.message;
  flash.message = null;
  return m;
}
