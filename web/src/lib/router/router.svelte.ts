/**
 * Minimal hash router (#/, #/sprint, #/library, #/settings). Hash routing needs no server
 * fallback and works unchanged in static (PWA) mode.
 */

export const ROUTES = ['home', 'sprint', 'library', 'settings'] as const;
export type Route = (typeof ROUTES)[number];

export function parseHash(hash: string): Route {
  const path = hash.replace(/^#\/?/, '').split(/[?#/]/)[0] ?? '';
  return (ROUTES as readonly string[]).includes(path) && path !== 'home' ? (path as Route) : 'home';
}

export function routeHref(route: Route): string {
  return route === 'home' ? '#/' : `#/${route}`;
}

class Router {
  route = $state<Route>('home');

  /** Follows location.hash. Returns a function that stops listening. */
  start(): () => void {
    const sync = () => {
      this.route = parseHash(window.location.hash);
    };
    sync();
    window.addEventListener('hashchange', sync);
    return () => window.removeEventListener('hashchange', sync);
  }
}

export const router = new Router();
