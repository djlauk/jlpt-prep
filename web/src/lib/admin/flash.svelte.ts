/** A one-time status message for the next admin page ("Saved."). */
export const flash = $state({ message: '' });

/** Returns the message and clears it. */
export function takeFlash(): string {
  const m = flash.message;
  flash.message = '';
  return m;
}
