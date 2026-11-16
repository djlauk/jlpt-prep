import type { Locale } from '../i18n/i18n.svelte';
import type { ThemePreference } from '../theme/theme';

/** "server": local Go backend, full admin. "static": PWA without backend (later). */
export type Mode = 'server' | 'static';

export interface AppInfo {
  version: string;
  dataDir: string;
  mode: Mode;
}

/** User preferences. Stored in settings.yaml (server) or browser storage (static). */
export interface Settings {
  language: Locale;
  theme: ThemePreference;
  /** Show furigana readings. */
  furigana: boolean;
  /** Default question count of a sprint. */
  sprintCount: number;
}

export interface SettingsState {
  settings: Settings;
  /** False while no settings file exists yet. */
  exists: boolean;
  /** Problems of the settings file. Non-empty: affected fields use defaults. */
  problems: LoadProblem[];
}

// Question content. Mirrors the JSON of the Go server (internal/content).
// Format of the source files: docs/question-format.md.

export const SECTIONS = ['listening', 'reading', 'grammar', 'vocabulary'] as const;
export type Section = (typeof SECTIONS)[number];

/** Language code (ISO 639-1) to text, in source order. */
export type LangMap = Record<string, string>;

export interface MediaImage {
  file: string;
  alt?: LangMap;
}

export interface MediaAudio {
  file: string;
  transcript?: string;
}

/** Fields shared by both formats. section, level, shuffle hold effective values. */
interface QuestionBase {
  id: string;
  section: Section;
  level: string;
  prompt?: string;
  image?: MediaImage;
  audio?: MediaAudio;
  explanation?: LangMap;
  tags?: string[];
  reference?: string;
}

export interface ChoiceQuestion extends QuestionBase {
  format: 'choice';
  options: string[];
  /** 1-based index into options. */
  answer: number;
  shuffle: boolean;
}

export interface OrderingQuestion extends QuestionBase {
  format: 'ordering';
  before?: string;
  /** Tokens in the correct order. */
  tokens: string[];
  after?: string;
  /** Other correct orders. */
  alternatives?: string[][];
}

export type Question = ChoiceQuestion | OrderingQuestion;

export interface Group {
  id: string;
  section: Section;
  level: string;
  text?: string;
  image?: MediaImage;
  audio?: MediaAudio;
  tags?: string[];
  questions: Question[];
}

export interface QuestionSet {
  /** File name in sets/. */
  id: string;
  schema: number;
  title: string;
  level: string;
  section?: Section;
  defaultLanguage: string;
  questions: Question[];
  groups: Group[];
}

export interface SetSummary {
  id: string;
  title: string;
  level: string;
  defaultLanguage: string;
  questionCount: number;
  groupCount: number;
  /** Questions per section; sections without questions are missing. */
  sections: Partial<Record<Section, number>>;
}

/** A problem found while loading sets. line 0 means the whole file. */
export interface LoadProblem {
  file: string;
  line: number;
  message: string;
}

export interface Library {
  sets: SetSummary[];
  problems: LoadProblem[];
  /** ISO 8601 timestamp of the last load. */
  loadedAt: string;
}

// Answer events. Mirrors internal/events; schema in docs/developers.md.

export const EVENT_SCHEMA_VERSION = 1;

export const RESULTS = ['correct', 'wrong', 'unknown', 'unanswered'] as const;
export type Result = (typeof RESULTS)[number];

export type SessionMode = 'sprint';
export type FeedbackMode = 'immediate' | 'end';

/** The result of one question in one session (one line in events.jsonl). */
export interface AnswerEvent {
  v: number;
  /** ISO 8601 timestamp. */
  ts: string;
  session: string;
  mode: SessionMode;
  feedback: FeedbackMode;
  question: string;
  /** null for single questions. */
  group: string | null;
  set: string;
  section: Section;
  format: 'choice' | 'ordering';
  result: Result;
  /** Time on screen in milliseconds, summed over visits. */
  ms: number;
  /** 1-based indices into the original options or tokens. null for unknown and unanswered. */
  chosen: number[] | null;
  /** Display order as 1-based indices into the original options or tokens. */
  order: number[];
}

export interface EventLog {
  events: AnswerEvent[];
  /** Skipped corrupt lines. */
  problems: LoadProblem[];
}

/**
 * The only way the frontend reaches data. Components never call fetch.
 * Implementations: RestRepository now, IndexedDB-backed later (static mode).
 */
export interface Repository {
  /** Feature detection: is a backend running? Never throws. */
  detectBackend(): Promise<boolean>;
  getInfo(): Promise<AppInfo>;
  /**
   * Stored settings with problems of the settings file. Settings kept in
   * browser storage by earlier versions are migrated once on the first call.
   */
  getSettings(): Promise<SettingsState>;
  /**
   * Saves all settings. A settings file with problems is only replaced with
   * overwrite: true; otherwise this throws RepositoryError with status 409.
   */
  saveSettings(settings: Settings, options?: { overwrite?: boolean }): Promise<SettingsState>;
  /** Loaded sets (summaries) and load problems. */
  listSets(): Promise<Library>;
  getSet(id: string): Promise<QuestionSet>;
  /** Reads all set files again. Returns the new state. */
  reload(): Promise<Library>;
  /** URL for a media file name (image or audio). */
  mediaUrl(file: string): string;
  /** All valid events in file order, plus skipped corrupt lines. */
  listEvents(): Promise<EventLog>;
  /** Appends one session's events. All or nothing. */
  appendEvents(events: AnswerEvent[]): Promise<void>;
}

export class RepositoryError extends Error {
  readonly status: number | undefined;

  constructor(message: string, status?: number) {
    super(message);
    this.name = 'RepositoryError';
    this.status = status;
  }
}
