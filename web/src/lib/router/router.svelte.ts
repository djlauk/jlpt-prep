/**
 * Minimal hash router (#/, #/sprint, #/conjugation, #/mini-exam, #/full-exam, #/library, #/settings). Hash routing
 * needs no server fallback and works unchanged in static (PWA) mode. Segments after the route are
 * parameters, each URI-encoded: #/library/<set>/<item>.
 */

export const ROUTES = ['home', 'sprint', 'conjugation', 'mini-exam', 'full-exam', 'progress', 'library', 'settings'] as const;
export type Route = (typeof ROUTES)[number];

export interface Location {
  route: Route;
  /** Decoded segments after the route. */
  params: string[];
}

export function parseLocation(hash: string): Location {
  const path = hash.replace(/^#\/?/, '').split(/[?#]/)[0] ?? '';
  const [head = '', ...rest] = path.split('/');
  if (!(ROUTES as readonly string[]).includes(head) || head === 'home') return { route: 'home', params: [] };
  const params: string[] = [];
  for (const seg of rest) {
    if (seg === '') continue;
    try {
      params.push(decodeURIComponent(seg));
    } catch {
      return { route: head as Route, params: [] }; // malformed escape: ignore the parameters
    }
  }
  return { route: head as Route, params };
}

export function parseHash(hash: string): Route {
  return parseLocation(hash).route;
}

export function routeHref(route: Route, ...params: string[]): string {
  const base = route === 'home' ? '#/' : `#/${route}`;
  return params.length === 0 ? base : `${base}/${params.map(encodeURIComponent).join('/')}`;
}

class Router {
  route = $state<Route>('home');
  params = $state<string[]>([]);

  /** Follows location.hash. Returns a function that stops listening. */
  start(): () => void {
    const sync = () => {
      const loc = parseLocation(window.location.hash);
      this.route = loc.route;
      this.params = loc.params;
    };
    sync();
    window.addEventListener('hashchange', sync);
    return () => window.removeEventListener('hashchange', sync);
  }

  /** Navigates to a route (adds a history entry). */
  go(route: Route, ...params: string[]): void {
    window.location.hash = routeHref(route, ...params);
  }
}

export const router = new Router();
