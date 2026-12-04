import { SessionFlow } from '../../lib/session/flow.svelte';

/** Composition and order live in settings (miniExam); the level only here. */
export interface MiniExamConfig {
  /** null: all levels. */
  level: string | null;
}

export const miniExam = new SessionFlow<MiniExamConfig>();
