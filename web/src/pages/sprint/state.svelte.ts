import type { FeedbackMode, Section } from '../../lib/repository';
import { SessionFlow } from '../../lib/session/flow.svelte';

export type { Phase, SaveState } from '../../lib/session/flow.svelte';

export interface SprintConfig {
  section: Section;
  /** null: all levels. */
  level: string | null;
  count: number;
  feedback: FeedbackMode;
}

export const sprint = new SessionFlow<SprintConfig>();
