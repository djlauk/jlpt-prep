// Pure translation logic, independent of Svelte state.

export type Catalog = Readonly<Record<string, string>>;

export type Params = Readonly<Record<string, string | number>>;

/**
 * Looks up key in the locale's catalog, then in the fallback catalog, then
 * returns the key itself so missing texts are visible but never crash.
 * Placeholders like {name} are replaced from params.
 */
export function translate(
  catalogs: Readonly<Record<string, Catalog>>,
  locale: string,
  fallback: string,
  key: string,
  params?: Params,
): string {
  const text = catalogs[locale]?.[key] ?? catalogs[fallback]?.[key] ?? key;
  if (!params) return text;
  return text.replace(/\{(\w+)\}/g, (match, name: string) =>
    name in params ? String(params[name]) : match,
  );
}
