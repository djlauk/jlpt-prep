import type { Locale } from '../i18n/i18n.svelte';
import type { ThemePreference } from '../theme/theme';
import type { AdjectiveClass } from '../conjugation/adjective';
import type { VerbClass } from '../conjugation/conjugate';
import type { AdjectiveFormKey, FormKey, VerbFormKey } from '../conjugation/forms';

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
  /** Answers per section in the main progress value. */
  statsWindow: number;
  /** Composition of the last started mini exam. */
  miniExam: MiniExamSetup;
  /** Plays per audio file in exams. */
  audioPlays: number;
  /** Setup of the last started conjugation drill. */
  conjugation: ConjugationSetup;
}

/**
 * Setup of one kind of word. A disabled kind keeps its levels and forms, so
 * switching it back on restores them.
 */
export interface ConjugationKindSetup<K extends string> {
  enabled: boolean;
  levels: string[];
  forms: K[];
}

/**
 * Conjugation drill setup. At least one kind is enabled; an enabled kind has
 * a level and a form.
 */
export interface ConjugationSetup {
  verbs: ConjugationKindSetup<VerbFormKey>;
  adjectives: ConjugationKindSetup<AdjectiveFormKey>;
  count: number;
  feedback: FeedbackMode;
}

/**
 * Mini exam composition: a count per section and the section order.
 * Vocabulary and grammar count questions; reading and listening count units
 * (a group, or a single question with its own material).
 */
export interface MiniExamSetup {
  /** Every section once. */
  order: Section[];
  vocabulary: number;
  grammar: number;
  reading: number;
  listening: number;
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

// Full exam structures. Mirrors internal/content (exam.go); file format in
// docs/exam-format.md.

export interface SectionCount {
  section: Section;
  count: number;
}

/** One timed part (a JLPT test section). */
export interface ExamPart {
  id: string;
  title: LangMap;
  minutes: number;
  /** Questions per section, in file order. */
  questions: SectionCount[];
}

export interface ScoringSection {
  id: string;
  title: LangMap;
  sections: Section[];
  max: number;
  pass: number;
}

export interface Exam {
  /** File name in exams/. */
  id: string;
  schema: number;
  title: LangMap;
  level: string;
  audioPlays: number;
  parts: ExamPart[];
  scoring: { passTotal: number; sections: ScoringSection[] };
}

export interface ExamList {
  exams: Exam[];
  /** File is "exams/<name>". */
  problems: LoadProblem[];
}

// Verb lists for the conjugation drill. Mirrors internal/content (verbs.go);
// file format in docs/verb-format.md.

export interface Verb {
  id: string;
  /** Dictionary form with furigana, 食[た]べる. */
  verb: string;
  class: VerbClass;
  /** Effective level (the list's unless set). */
  level: string;
  meaning: LangMap;
  tags: string[];
  /** Forms not drilled for this verb. */
  skip: VerbFormKey[];
}

export interface VerbList {
  /** File name in verbs/. */
  id: string;
  schema: number;
  title: string;
  level: string;
  defaultLanguage: string;
  verbs: Verb[];
}

export interface VerbLists {
  lists: VerbList[];
  /** File is "verbs/<name>". */
  problems: LoadProblem[];
}

// Adjective lists, the same shape (adjectives.go; docs/adjective-format.md).

export interface Adjective {
  id: string;
  /** Dictionary form with furigana, without な: 高[たか]い, 静[しず]か. */
  adjective: string;
  class: AdjectiveClass;
  /** Effective level (the list's unless set). */
  level: string;
  meaning: LangMap;
  tags: string[];
  /** Forms not drilled for this adjective. */
  skip: AdjectiveFormKey[];
}

export interface AdjectiveList {
  /** File name in adjectives/. */
  id: string;
  schema: number;
  title: string;
  level: string;
  defaultLanguage: string;
  adjectives: Adjective[];
}

export interface AdjectiveLists {
  lists: AdjectiveList[];
  /** File is "adjectives/<name>". */
  problems: LoadProblem[];
}

// Answer events. Mirrors internal/events; schema in docs/developers.md.

export const EVENT_SCHEMA_VERSION = 1;

export const RESULTS = ['correct', 'wrong', 'unknown', 'unanswered'] as const;
export type Result = (typeof RESULTS)[number];

export type SessionMode = 'sprint' | 'mini_exam' | 'full_exam';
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

/** The result of one conjugation drill item (mode conjugation). */
export interface ConjugationEvent {
  v: number;
  /** ISO 8601 timestamp. */
  ts: string;
  session: string;
  mode: 'conjugation';
  feedback: FeedbackMode;
  /** Verb ID. */
  question: string;
  group: null;
  /** Verb list file name. */
  set: string;
  section: 'conjugation';
  format: 'typed';
  result: Result;
  ms: number;
  chosen: null;
  order: null;
  form: FormKey;
  /** The normalized input; missing for unknown and unanswered. */
  typed?: string;
  /** Present (true) when the form's pattern was shown before answering. */
  hint?: true;
}

/** Any line of events.jsonl. */
export type StoredEvent = AnswerEvent | ConjugationEvent;

export interface EventLog {
  /** Question events (sprint and exams). */
  events: AnswerEvent[];
  /** Conjugation drill events, kept apart so section statistics never see them. */
  conjugation: ConjugationEvent[];
  /** Skipped corrupt lines. */
  problems: LoadProblem[];
}

/**
 * The only way the frontend reaches data. Components never call fetch.
 * Implementations: RestRepository now, IndexedDB-backed later (static mode).
 */
export interface Repository extends AdminRepository {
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
  /** Reads all set, exam, and verb list files again. Returns the new state. */
  reload(): Promise<Library>;
  /** Loaded full exam structures and their load problems. */
  listExams(): Promise<ExamList>;
  /** The saved running full exam (opaque JSON, checked by the session layer), or null. */
  getExamDraft(): Promise<unknown>;
  /** Saves the running full exam. False if it could not be stored. */
  saveExamDraft(draft: unknown): Promise<boolean>;
  clearExamDraft(): Promise<void>;
  /** URL for a media file name (image or audio). */
  mediaUrl(file: string): string;
  /** All valid events in file order, plus skipped corrupt lines. */
  listEvents(): Promise<EventLog>;
  /** Appends one session's events. All or nothing. */
  appendEvents(events: StoredEvent[]): Promise<void>;
  /** Loaded verb lists and their load problems. */
  listVerbs(): Promise<VerbLists>;
  /** Loaded adjective lists and their load problems. */
  listAdjectives(): Promise<AdjectiveLists>;
  /** The events file as it is (progress export). */
  exportProgress(): Promise<ExportFile>;
  /**
   * Starts progress anew. The events file is kept as a backup; returns its
   * name, or null when there was nothing to reset.
   */
  resetProgress(): Promise<string | null>;
}

/** Error codes of the admin API (docs/developers.md, "Admin API"). */
export type AdminErrorCode =
  | 'bad-request'
  | 'not-found'
  | 'exists'
  | 'revision'
  | 'revision-required'
  | 'read-only'
  | 'invalid'
  | 'media-exists'
  | 'too-large'
  | 'stale'
  | 'internal';

export interface RepositoryErrorDetails {
  /** Admin API error code. */
  code?: AdminErrorCode;
  /** The server's message. */
  serverMessage?: string;
  /** For code "invalid": what is wrong. */
  problems?: LoadProblem[];
  /** For code "media-exists": a free file name. */
  suggestion?: string;
}

export class RepositoryError extends Error {
  readonly status: number | undefined;
  readonly details: RepositoryErrorDetails;

  constructor(message: string, status?: number, details: RepositoryErrorDetails = {}) {
    super(message);
    this.name = 'RepositoryError';
    this.status = status;
    this.details = details;
  }
}

// Admin: set files as written (no defaults applied), for editing.
// Field names are the YAML names of docs/question-format.md.

/** Fields of a question or group as written in the file. */
export type RawData = Record<string, unknown>;

export interface RawItem {
  /** Empty when missing or invalid. */
  id: string;
  line: number;
  data: RawData;
  /** False without a usable id: fix by hand. */
  editable: boolean;
  problems: LoadProblem[];
}

export interface RawGroup extends RawItem {
  questions: RawItem[];
}

export interface RawSet {
  /** File name. */
  id: string;
  /** Send back with every write (If-Match). */
  revision: string;
  /** False on a YAML syntax error. */
  editable: boolean;
  readOnlyReason?: string;
  /** Top-level fields except questions and groups. */
  header: RawData;
  questions: RawItem[];
  groups: RawGroup[];
  problems: LoadProblem[];
}

export interface SetHeader {
  title: string;
  level: string;
  section?: Section;
  default_language: string;
}

export interface MediaUse {
  set: string;
  /** Question or group id; empty if it has none. */
  id: string;
}

export interface MediaFile {
  name: string;
  kind: 'image' | 'audio';
  size: number;
  /** Empty: orphaned. */
  usedBy: MediaUse[];
}

export interface MediaList {
  files: MediaFile[];
  /** Set files that couldn't be scanned (syntax errors); deleting is blocked. */
  unscanned: string[];
}

/** What to do when an upload's name exists with different content. */
export type OnConflict = '' | 'rename' | 'replace';

export interface UploadResult {
  /** Stored name (differs after a rename). */
  name: string;
  /** Same name and content existed; nothing written. */
  reused: boolean;
}

/** A file to save (export). */
export interface ExportFile {
  name: string;
  data: Blob;
}

export type ImportItemStatus = 'new' | 'updated' | 'unchanged' | 'skipped';

/** One top-level question or group of an import. */
export interface ImportItem {
  /** Empty when missing or invalid. */
  id: string;
  kind: 'question' | 'group';
  /** Number of questions (1 for a question). */
  questions: number;
  /** Incoming set file and line. */
  file: string;
  line: number;
  status: ImportItemStatus;
  /** Local set file it goes to (not for skipped items). */
  target?: string;
}

export type ImportMediaStatus = 'new' | 'unchanged' | 'conflict' | 'unused';

export interface ImportMedia {
  name: string;
  size: number;
  status: ImportMediaStatus;
  /** For conflicts: the name used for "keep both". */
  suggestion?: string;
}

/** Counts questions; a group counts its questions. */
export interface ImportCounts {
  new: number;
  updated: number;
  unchanged: number;
  skipped: number;
}

/** What an import would do. Nothing is written yet. */
export interface ImportPreview {
  token: string;
  expires: string;
  items: ImportItem[];
  media: ImportMedia[];
  /** Referenced, but neither in the import nor in media/. */
  missingMedia: string[];
  /** Problems of the import; affected items are skipped. */
  problems: LoadProblem[];
  /** Problems the import would cause in local files. Not empty: can't import. */
  blocked: LoadProblem[];
  counts: ImportCounts;
}

/** Resolves a media conflict on import. */
export type MediaChoice = 'keep-both' | 'replace' | 'skip';

export interface ImportOptions {
  /** Confirms importing without the skipped items. */
  validOnly: boolean;
  /** One choice per media conflict. */
  media: Record<string, MediaChoice>;
}

export interface ImportResult {
  /** Set files written. */
  files: string[];
  /** Media files written. */
  media: string[];
  counts: ImportCounts;
}

/** Admin operations (server mode only). */
export interface AdminRepository {
  getRawSet(set: string): Promise<RawSet>;
  createSet(name: string, header: SetHeader): Promise<RawSet>;
  updateSetHeader(set: string, revision: string, header: SetHeader): Promise<RawSet>;
  /** Moves the set file to backups/. Returns the backup file name. */
  deleteSet(set: string, revision: string): Promise<string>;
  /** Appends a question (to a group if groupId is given). Returns the new set and id. */
  addQuestion(set: string, revision: string, data: RawData, groupId?: string): Promise<{ set: RawSet; id: string }>;
  /** Appends a group with its questions (data.questions, without ids). */
  addGroup(set: string, revision: string, data: RawData): Promise<{ set: RawSet; id: string }>;
  /** Replaces the fields of a question or group (group: without questions). */
  updateItem(set: string, revision: string, id: string, data: RawData): Promise<RawSet>;
  deleteItem(set: string, revision: string, id: string): Promise<RawSet>;
  listMedia(): Promise<MediaList>;
  uploadMedia(file: Blob, name: string, onConflict?: OnConflict): Promise<UploadResult>;
  /** Deletes an orphaned media file. */
  deleteMedia(name: string): Promise<void>;
  /** Sets as ZIP with their media, or one set file as YAML. */
  exportSets(sets: string[], format?: 'zip' | 'yaml'): Promise<ExportFile>;
  /** Checks an import file (ZIP or set file) and stages it on the server. */
  previewImport(file: Blob, name: string): Promise<ImportPreview>;
  applyImport(token: string, options: ImportOptions): Promise<ImportResult>;
  discardImport(token: string): Promise<void>;
}
