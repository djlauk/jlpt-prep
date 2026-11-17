import { describe, expect, it } from 'vitest';
import type { RawSet } from '../repository';
import {
  emptyQuestion,
  filterRows,
  groupFromRaw,
  groupToRaw,
  headerFromRaw,
  headerToRaw,
  isValidSetName,
  NO_FILTER,
  parseAlternative,
  questionFromRaw,
  questionToRaw,
  rows,
  sanitizeMediaName,
  setLanguages,
  suggestSetName,
} from './model';

const choice = {
  id: 'q1',
  section: 'vocabulary',
  prompt: '新聞[しんぶん]を＿＿＿。',
  options: ['よみます', 'ききます', 'みせます'],
  answer: 1,
  shuffle: false,
  image: { file: 'a.png', alt: { en: 'A', de: 'B' } },
  explanation: { de: 'D', en: 'E' },
  tags: ['context', 'verbs'],
  reference: 'https://example.org',
};

function withoutId(data: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(Object.entries(data).filter(([k]) => k !== 'id'));
}

const ordering = {
  id: 'q2',
  section: 'grammar',
  format: 'ordering',
  before: 'わたしは',
  tokens: ['毎日', '日本語を', '勉強して', 'います'],
  after: '。',
  alternatives: [['日本語を', '毎日', '勉強して', 'います']],
};

describe('question form', () => {
  it('round-trips a choice question (keeps language order)', () => {
    const f = questionFromRaw(choice);
    expect(f.shuffle).toBe('off');
    expect(f.tags).toBe('context, verbs');
    const { data, badAlternatives } = questionToRaw(f, false);
    expect(data).toEqual(withoutId(choice));
    expect(Object.keys(data['explanation'] as object)).toEqual(['de', 'en']);
    expect(badAlternatives).toEqual([]);
  });

  it('round-trips an ordering question; alternatives as token numbers', () => {
    const f = questionFromRaw(ordering);
    expect(f.alternatives).toEqual(['2 1 3 4']);
    expect(questionToRaw(f, false).data).toEqual(withoutId(ordering));
  });

  it('reports alternatives that are no reordering', () => {
    const f = { ...questionFromRaw(ordering), alternatives: ['2 1 3 4', '1 1 2 3', '', 'x'] };
    const out = questionToRaw(f, false);
    expect(out.badAlternatives).toEqual([1, 3]);
    expect(out.data['alternatives']).toEqual([['日本語を', '毎日', '勉強して', 'います']]);
  });

  it('leaves out empty fields and section/level inside a group', () => {
    const f = { ...emptyQuestion(), section: 'grammar' as const, level: 'N4', options: ['a', ' ', 'b', 'c'], answer: 2 };
    expect(questionToRaw(f, true).data).toEqual({ options: ['a', 'b', 'c'], answer: 2 });
    expect(questionToRaw(f, false).data).toEqual({ section: 'grammar', level: 'N4', options: ['a', 'b', 'c'], answer: 2 });
  });

  it('drops empty language rows and keeps multi-line text', () => {
    const f = {
      ...emptyQuestion(),
      options: ['a', 'b', 'c'],
      answer: 1,
      audioFile: 'x.mp3',
      transcript: 'A：はい\nB：いいえ',
      explanation: [{ lang: 'en', text: 'E' }, { lang: '', text: 'lost' }, { lang: 'de', text: '  ' }],
    };
    expect(questionToRaw(f, false).data).toEqual({
      options: ['a', 'b', 'c'],
      answer: 1,
      audio: { file: 'x.mp3', transcript: 'A：はい\nB：いいえ' },
      explanation: { en: 'E' },
    });
  });

  it('reads broken data without throwing and lists unknown fields', () => {
    const f = questionFromRaw({ id: 'x', options: 'not a list', answer: 'one', anwser: 2, explanation: 'text' });
    expect(f.options).toEqual([]);
    expect(f.answer).toBe(0);
    expect(f.explanation).toEqual([]);
    expect(f.unknown).toEqual(['anwser']);
  });

  it('splits tags on commas, also Japanese ones', () => {
    const f = { ...emptyQuestion(), options: ['a', 'b', 'c'], answer: 1, tags: 'te-form、 verbs, ,x' };
    expect(questionToRaw(f, false).data['tags']).toEqual(['te-form', 'verbs', 'x']);
  });
});

describe('parseAlternative', () => {
  it.each([
    ['2 1 3', 3, [2, 1, 3]],
    ['2,1,3', 3, [2, 1, 3]],
    [' 3  2 1 ', 3, [3, 2, 1]],
    ['1 2', 3, null],
    ['1 2 2', 3, null],
    ['1 2 4', 3, null],
    ['1.5 2 3', 3, null],
  ])('%s (%d tokens)', (text, n, want) => {
    expect(parseAlternative(text, n)).toEqual(want);
  });
});

describe('group and header forms', () => {
  it('round-trips a group without its questions', () => {
    const g = { id: 'g1', section: 'reading', text: 'line 1\nline 2', audio: { file: 'a.mp3' }, tags: ['diary'], questions: [] };
    const f = groupFromRaw(g);
    expect(f.unknown).toEqual([]);
    expect(groupToRaw(f)).toEqual({ section: 'reading', text: 'line 1\nline 2', audio: { file: 'a.mp3' }, tags: ['diary'] });
  });

  it('round-trips a header; section optional', () => {
    const h = { schema: 1, title: 'T', level: 'N4', default_language: 'de' };
    expect(headerToRaw(headerFromRaw(h))).toEqual({ title: 'T', level: 'N4', default_language: 'de' });
    expect(headerToRaw({ ...headerFromRaw(h), section: 'grammar' })).toMatchObject({ section: 'grammar' });
  });
});

const set: RawSet = {
  id: 's.yaml',
  revision: 'r',
  editable: true,
  header: { schema: 1, title: 'S', level: 'N4', section: 'grammar', default_language: 'en' },
  questions: [
    { id: 'q1', line: 7, data: { id: 'q1', prompt: 'a', explanation: { en: 'E', de: 'D' }, tags: ['x'] }, editable: true, problems: [] },
    { id: 'q2', line: 12, data: { id: 'q2', section: 'vocabulary', level: 'N5', prompt: 'b', explanation: { en: 'E' } }, editable: true, problems: [] },
  ],
  groups: [
    {
      id: 'g1',
      line: 20,
      data: { id: 'g1', section: 'reading', text: 'T', tags: ['diary'] },
      editable: true,
      problems: [],
      questions: [{ id: 'q3', line: 24, data: { id: 'q3', prompt: 'c' }, editable: true, problems: [{ file: 's.yaml', line: 25, message: 'm' }] }],
    },
  ],
  problems: [],
};

describe('rows and filters', () => {
  it('collects the languages of a set', () => {
    expect(setLanguages(set)).toEqual(['en', 'de']);
  });

  it('builds rows with effective values and missing translations', () => {
    const r = rows(set);
    expect(r.map((x) => [x.kind, x.id, x.section, x.level])).toEqual([
      ['question', 'q1', 'grammar', 'N4'],
      ['question', 'q2', 'vocabulary', 'N5'],
      ['group', 'g1', 'reading', 'N4'],
      ['question', 'q3', 'reading', 'N4'],
    ]);
    expect(r[1]?.missing).toEqual(['de']);
    expect(r[3]?.missing).toEqual(['en', 'de']);
    expect(r[3]?.tags).toEqual(['diary']);
    expect(r[3]?.groupId).toBe('g1');
  });

  it('filters questions and keeps the groups of visible questions', () => {
    const r = rows(set);
    const ids = (f: Partial<typeof NO_FILTER>) => filterRows(r, { ...NO_FILTER, ...f }).map((x) => x.id);
    expect(ids({})).toEqual(['q1', 'q2', 'g1', 'q3']);
    expect(ids({ section: 'reading' })).toEqual(['g1', 'q3']);
    expect(ids({ level: 'N5' })).toEqual(['q2']);
    expect(ids({ language: 'de' })).toEqual(['q1']);
    expect(ids({ tag: 'diary' })).toEqual(['g1', 'q3']);
    expect(ids({ missingOnly: true })).toEqual(['q2', 'g1', 'q3']);
    expect(ids({ problemsOnly: true })).toEqual(['g1', 'q3']);
  });
});

describe('names', () => {
  it.each([
    ['park.png', 'park.png'],
    ['My Photo.PNG', 'My-Photo.png'],
    ['C:\\Users\\me\\Pictures\\café map.jpg', 'cafe-map.jpg'],
    ['../../evil.png', 'evil.png'],
    ['.hidden.png', 'hidden.png'],
    ['駅の地図.webp', 'file.webp'],
    ['a..b.mp3', 'a.b.mp3'],
    ['track 01 (final).ogg', 'track-01-final.ogg'],
    ['notes.txt', ''],
    ['noext', ''],
  ])('sanitizeMediaName(%j) = %j', (input, want) => {
    expect(sanitizeMediaName(input)).toBe(want);
  });

  it('suggests set names from titles', () => {
    expect(suggestSetName('Course week 3')).toBe('course-week-3.yaml');
    expect(suggestSetName('Übung: Woche 4!')).toBe('ubung-woche-4.yaml');
    expect(suggestSetName('日本語')).toBe('new-set.yaml');
  });

  it.each([
    ['a.yaml', true],
    ['Woche 3.yml', true],
    ['../a.yaml', false],
    ['a/b.yaml', false],
    ['.a.yaml', false],
    ['a.txt', false],
    [' a.yaml', false],
    ['a:b.yaml', false],
  ])('isValidSetName(%j) = %j', (name, want) => {
    expect(isValidSetName(name)).toBe(want);
  });
});
