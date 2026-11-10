/** Random number in [0, 1). Injected so tests can use a fixed seed. */
export type Rng = () => number;

export const defaultRng: Rng = () => Math.random();

/** Deterministic generator (mulberry32) for tests. */
export function seededRng(seed: number): Rng {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

/** Fisher-Yates shuffle into a new array. */
export function shuffle<T>(items: readonly T[], rng: Rng): T[] {
  const out = [...items];
  for (let i = out.length - 1; i > 0; i--) {
    const j = Math.floor(rng() * (i + 1));
    [out[i], out[j]] = [out[j] as T, out[i] as T];
  }
  return out;
}

/** 1..n */
export function identity(n: number): number[] {
  return Array.from({ length: n }, (_, i) => i + 1);
}

const BASE62 = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz';

/** Random 22-character base62 ID (same shape as question IDs). */
export function newSessionId(): string {
  const out: string[] = [];
  const buf = new Uint8Array(32);
  while (out.length < 22) {
    crypto.getRandomValues(buf);
    for (const b of buf) {
      // 248 = 4 * 62: rejecting larger bytes keeps the distribution uniform.
      if (b < 248 && out.length < 22) out.push(BASE62[b % 62] as string);
    }
  }
  return out.join('');
}

/** Epoch ms as ISO 8601 (UTC). */
export function isoTime(ms: number): string {
  return new Date(ms).toISOString();
}
