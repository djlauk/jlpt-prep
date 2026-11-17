/**
 * Admin form models: raw item data (YAML field names, docs/question-format.md)
 * to form state and back, plus table rows, filters, and name suggestions.
 * Pure functions; validation proper happens on the server.
 */
import { SECTIONS, type RawData, type RawItem, type RawSet, type Section } from '../repository';

export const LEVELS = ['N5', 'N4', 'N3', 'N2', 'N1'] as const;

/** One entry of a language map (explanation, alt text). */
export interface LangRow {
  lang: string;
  text: string;
}

export type ShuffleChoice = 'default' | 'on' | 'off';

export interface QuestionForm {
  /** '' = not set (inherits; always '' inside a group). */
  section: Section | '';
  level: string;
  format: 'choice' | 'ordering';
  prompt: string;
  options: string[];
  /** 1-based; 0 = none chosen. */
  answer: number;
  shuffle: ShuffleChoice;
  before: string;
  /** In the correct order. */
  tokens: string[];
  after: string;
  /** Other correct orders as token numbers, e.g. "2 1 3 4". */
  alternatives: string[];
  imageFile: string;
  imageAlt: LangRow[];
  audioFile: string;
  transcript: string;
  explanation: LangRow[];
  /** Comma-separated. */
  tags: string;
  reference: string;
  /** Fields in the file this form doesn't know; saving removes them. */
  unknown: string[];
}

export interface GroupForm {
  section: Section | '';
  level: string;
  text: string;
  imageFile: string;
  imageAlt: LangRow[];
  audioFile: string;
  transcript: string;
  tags: string;
  unknown: string[];
}

export interface HeaderForm {
  title: string;
  level: string;
  section: Section | '';
  defaultLanguage: string;
}

const QUESTION_FIELDS = [
  'id', 'section', 'level', 'format', 'prompt', 'options', 'answer', 'shuffle', 'before', 'tokens',
  'after', 'alternatives', 'image', 'audio', 'explanation', 'tags', 'reference',
];
const GROUP_FIELDS = ['id', 'section', 'level', 'text', 'image', 'audio', 'tags', 'questions'];

// Raw data may come from a broken item: read every value defensively.

function str(v: unknown): string {
  if (typeof v === 'string') return v;
  if (typeof v === 'number' || typeof v === 'boolean') return String(v);
  return '';
}

function strList(v: unknown): string[] {
  return Array.isArray(v) ? v.map(str) : [];
}

function obj(v: unknown): RawData {
  return typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as RawData) : {};
}

function section(v: unknown): Section | '' {
  return (SECTIONS as readonly string[]).includes(str(v)) ? (str(v) as Section) : '';
}

function langRows(v: unknown): LangRow[] {
  return Object.entries(obj(v)).map(([lang, text]) => ({ lang, text: str(text) }));
}

function unknownFields(data: RawData, known: string[]): string[] {
  return Object.keys(data).filter((k) => !known.includes(k));
}

export function emptyQuestion(): QuestionForm {
  return {
    section: '', level: '', format: 'choice', prompt: '', options: ['', '', '', ''], answer: 0, shuffle: 'default',
    before: '', tokens: ['', ''], after: '', alternatives: [], imageFile: '', imageAlt: [], audioFile: '',
    transcript: '', explanation: [], tags: '', reference: '', unknown: [],
  };
}

export function emptyGroup(): GroupForm {
  return { section: '', level: '', text: '', imageFile: '', imageAlt: [], audioFile: '', transcript: '', tags: '', unknown: [] };
}

export function questionFromRaw(data: RawData): QuestionForm {
  const format = str(data['format']) === 'ordering' ? 'ordering' : 'choice';
  const tokens = strList(data['tokens']);
  const shuffle = data['shuffle'];
  const image = obj(data['image']);
  const audio = obj(data['audio']);
  const answer = typeof data['answer'] === 'number' && Number.isInteger(data['answer']) ? data['answer'] : 0;
  return {
    section: section(data['section']),
    level: str(data['level']),
    format,
    prompt: str(data['prompt']),
    options: format === 'choice' ? strList(data['options']) : ['', '', '', ''],
    answer,
    shuffle: shuffle === true ? 'on' : shuffle === false ? 'off' : 'default',
    before: str(data['before']),
    tokens: format === 'ordering' ? tokens : ['', ''],
    after: str(data['after']),
    alternatives: Array.isArray(data['alternatives'])
      ? data['alternatives'].map((alt) =>
          strList(alt)
            .map((t) => {
              const i = tokens.indexOf(t);
              return i >= 0 ? String(i + 1) : '?';
            })
            .join(' '),
        )
      : [],
    imageFile: str(image['file']),
    imageAlt: langRows(image['alt']),
    audioFile: str(audio['file']),
    transcript: str(audio['transcript']),
    explanation: langRows(data['explanation']),
    tags: strList(data['tags']).join(', '),
    reference: str(data['reference']),
    unknown: unknownFields(data, QUESTION_FIELDS),
  };
}

export function groupFromRaw(data: RawData): GroupForm {
  const image = obj(data['image']);
  const audio = obj(data['audio']);
  return {
    section: section(data['section']),
    level: str(data['level']),
    text: str(data['text']),
    imageFile: str(image['file']),
    imageAlt: langRows(image['alt']),
    audioFile: str(audio['file']),
    transcript: str(audio['transcript']),
    tags: strList(data['tags']).join(', '),
    unknown: unknownFields(data, GROUP_FIELDS),
  };
}

function langMap(rows: LangRow[]): Record<string, string> | undefined {
  const entries = rows.map((r) => [r.lang.trim(), r.text] as const).filter(([l, t]) => l !== '' && t.trim() !== '');
  return entries.length > 0 ? Object.fromEntries(entries) : undefined;
}

function tagList(tags: string): string[] | undefined {
  const list = tags.split(/[,、]/).map((t) => t.trim()).filter((t) => t !== '');
  return list.length > 0 ? list : undefined;
}

/** Removes undefined values, so the field is left out of the file. */
function compact(data: Record<string, unknown>): RawData {
  return Object.fromEntries(Object.entries(data).filter(([, v]) => v !== undefined));
}

function media(file: string, extra: Record<string, unknown>): RawData | undefined {
  return file.trim() === '' ? undefined : compact({ file: file.trim(), ...extra });
}

const nonEmpty = (s: string) => (s.trim() === '' ? undefined : s);

/**
 * Parses an alternative ("2 1 3 4") into token numbers. null if it is not a
 * reordering of all tokens.
 */
export function parseAlternative(text: string, tokenCount: number): number[] | null {
  const nums = text.trim().split(/[\s,]+/).filter((s) => s !== '').map(Number);
  if (nums.length !== tokenCount || nums.some((n) => !Number.isInteger(n) || n < 1 || n > tokenCount)) return null;
  return new Set(nums).size === tokenCount ? nums : null;
}

export interface QuestionOutput {
  data: RawData;
  /** Indices of alternatives that are not a reordering of all tokens. */
  badAlternatives: number[];
}

/**
 * Builds the data to save. Empty fields are left out. inGroup drops section
 * and level (not allowed on group questions).
 */
export function questionToRaw(f: QuestionForm, inGroup: boolean): QuestionOutput {
  const badAlternatives: number[] = [];
  const common = {
    section: inGroup || f.section === '' ? undefined : f.section,
    level: inGroup || f.level === '' ? undefined : f.level,
  };
  const tail = {
    image: media(f.imageFile, { alt: langMap(f.imageAlt) }),
    audio: media(f.audioFile, { transcript: nonEmpty(f.transcript) }),
    explanation: langMap(f.explanation),
    tags: tagList(f.tags),
    reference: nonEmpty(f.reference.trim()),
  };
  if (f.format === 'choice') {
    return {
      data: compact({
        ...common,
        prompt: nonEmpty(f.prompt),
        options: f.options.filter((o) => o.trim() !== ''),
        answer: f.answer,
        shuffle: f.shuffle === 'default' ? undefined : f.shuffle === 'on',
        ...tail,
      }),
      badAlternatives,
    };
  }
  const tokens = f.tokens.filter((t) => t.trim() !== '');
  const alternatives: string[][] = [];
  f.alternatives.forEach((text, i) => {
    if (text.trim() === '') return;
    const nums = parseAlternative(text, tokens.length);
    if (nums === null) badAlternatives.push(i);
    else alternatives.push(nums.map((n) => tokens[n - 1] ?? ''));
  });
  return {
    data: compact({
      ...common,
      format: 'ordering',
      prompt: nonEmpty(f.prompt),
      before: nonEmpty(f.before),
      tokens,
      after: nonEmpty(f.after),
      alternatives: alternatives.length > 0 ? alternatives : undefined,
      ...tail,
    }),
    badAlternatives,
  };
}

export function groupToRaw(f: GroupForm): RawData {
  return compact({
    section: f.section === '' ? undefined : f.section,
    level: f.level === '' ? undefined : f.level,
    text: nonEmpty(f.text),
    image: media(f.imageFile, { alt: langMap(f.imageAlt) }),
    audio: media(f.audioFile, { transcript: nonEmpty(f.transcript) }),
    tags: tagList(f.tags),
  });
}

export function headerFromRaw(h: RawData): HeaderForm {
  return { title: str(h['title']), level: str(h['level']), section: section(h['section']), defaultLanguage: str(h['default_language']) };
}

export function headerToRaw(f: HeaderForm): { title: string; level: string; section?: Section; default_language: string } {
  const out: { title: string; level: string; section?: Section; default_language: string } = {
    title: f.title,
    level: f.level,
    default_language: f.defaultLanguage.trim(),
  };
  if (f.section !== '') out.section = f.section;
  return out;
}

// Table rows and filters.

export interface Row {
  kind: 'question' | 'group';
  id: string;
  /** Group of a group question. */
  groupId: string | null;
  line: number;
  /** Effective values (own, group, or set default). '' if unknown. */
  section: string;
  level: string;
  format: 'choice' | 'ordering' | '';
  /** Prompt (question) or text (group), may contain furigana. */
  summary: string;
  tags: string[];
  /** Explanation languages. */
  languages: string[];
  /** Languages of the set the explanation lacks (questions only). */
  missing: string[];
  problems: number;
  editable: boolean;
}

/** Languages a set uses: its default language plus all explanation languages. */
export function setLanguages(set: RawSet): string[] {
  const langs = new Set<string>();
  const dl = str(set.header['default_language']);
  if (dl) langs.add(dl);
  const add = (q: RawItem) => Object.keys(obj(q.data['explanation'])).forEach((l) => langs.add(l));
  set.questions.forEach(add);
  set.groups.forEach((g) => g.questions.forEach(add));
  return [...langs];
}

export function rows(set: RawSet): Row[] {
  const langs = setLanguages(set);
  const header = set.header;
  const question = (q: RawItem, group: RawItem | null): Row => {
    const d = q.data;
    const own = Object.keys(obj(d['explanation']));
    const fmt = str(d['format']) || 'choice';
    return {
      kind: 'question',
      id: q.id,
      groupId: group ? group.id : null,
      line: q.line,
      section: str(group ? group.data['section'] : d['section']) || str(header['section']),
      level: str(group ? group.data['level'] : d['level']) || str(header['level']),
      format: fmt === 'choice' || fmt === 'ordering' ? fmt : '',
      summary: str(d['prompt']),
      tags: [...strList(group?.data['tags']), ...strList(d['tags'])],
      languages: own,
      missing: langs.filter((l) => !own.includes(l)),
      problems: q.problems.length,
      editable: q.editable,
    };
  };
  const out: Row[] = set.questions.map((q) => question(q, null));
  for (const g of set.groups) {
    out.push({
      kind: 'group',
      id: g.id,
      groupId: null,
      line: g.line,
      section: str(g.data['section']) || str(header['section']),
      level: str(g.data['level']) || str(header['level']),
      format: '',
      summary: str(g.data['text']),
      tags: strList(g.data['tags']),
      languages: [],
      missing: [],
      problems: g.problems.length,
      editable: g.editable,
    });
    out.push(...g.questions.map((q) => question(q, g)));
  }
  return out;
}

export interface Filter {
  level: string;
  section: string;
  /** Explanation language that must be present. */
  language: string;
  tag: string;
  missingOnly: boolean;
  problemsOnly: boolean;
}

export const NO_FILTER: Filter = { level: '', section: '', language: '', tag: '', missingOnly: false, problemsOnly: false };

function matches(r: Row, f: Filter): boolean {
  return (
    (f.level === '' || r.level === f.level) &&
    (f.section === '' || r.section === f.section) &&
    (f.language === '' || r.languages.includes(f.language)) &&
    (f.tag === '' || r.tags.includes(f.tag)) &&
    (!f.missingOnly || r.missing.length > 0) &&
    (!f.problemsOnly || r.problems > 0)
  );
}

/** Filters question rows. A group row stays when one of its questions matches. */
export function filterRows(all: Row[], f: Filter): Row[] {
  const visible = all.filter((r) => r.kind === 'question' && matches(r, f));
  const groups = new Set(visible.map((r) => r.groupId).filter((g) => g !== null));
  const groupProblems = f.problemsOnly ? all.filter((r) => r.kind === 'group' && r.problems > 0).map((r) => r.id) : [];
  groupProblems.forEach((g) => groups.add(g));
  return all.filter((r) => (r.kind === 'group' ? groups.has(r.id) : visible.includes(r)));
}

export function allTags(all: Row[]): string[] {
  return [...new Set(all.flatMap((r) => r.tags))].sort();
}

// Names.

const MEDIA_EXTENSIONS = ['.png', '.jpg', '.jpeg', '.webp', '.svg', '.mp3', '.ogg'];

/**
 * Suggests a valid media file name for an uploaded file: no folders, only
 * A-Z a-z 0-9 . _ -, lowercase extension. '' if the extension is not allowed.
 * The server never renames; it only accepts valid names.
 */
export function sanitizeMediaName(fileName: string): string {
  const base = fileName.split(/[/\\]/).pop() ?? '';
  const dot = base.lastIndexOf('.');
  if (dot <= 0) return '';
  const ext = base.slice(dot).toLowerCase();
  if (!MEDIA_EXTENSIONS.includes(ext)) return '';
  let stem = base
    .slice(0, dot)
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '') // drop accents: é -> e
    .replace(/[^A-Za-z0-9._-]+/g, '-')
    .replace(/\.{2,}/g, '.')
    .replace(/-{2,}/g, '-')
    .replace(/^[.-]+|[.-]+$/g, '');
  if (stem === '') stem = 'file';
  return (stem.slice(0, 150) + ext).replace(/\.\./g, '.');
}

/** Suggests a set file name from a title: "Course week 3" -> "course-week-3.yaml". */
export function suggestSetName(title: string): string {
  const slug = title
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 60);
  return (slug || 'new-set') + '.yaml';
}

/** Mirrors editor.ValidSetName (Go). */
export function isValidSetName(name: string): boolean {
  return (
    name.length <= 200 &&
    /\.(yaml|yml)$/i.test(name) &&
    !name.startsWith('.') &&
    !name.includes('..') &&
    !/[/\\:*?"<>|]/.test(name) &&
    ![...name].some((c) => c.charCodeAt(0) < 0x20 || c.charCodeAt(0) === 0x7f) &&
    name.trim() === name
  );
}
