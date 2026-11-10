// Builders for session tests. Not used by the app.
import type { ChoiceQuestion, Group, OrderingQuestion, QuestionSet, Section } from '../repository';

export function choice(id: string, section: Section = 'grammar', extra: Partial<ChoiceQuestion> = {}): ChoiceQuestion {
  return {
    id,
    section,
    level: 'N4',
    format: 'choice',
    prompt: `prompt ${id}`,
    options: ['a', 'b', 'c', 'd'],
    answer: 2,
    shuffle: section !== 'listening',
    ...extra,
  };
}

export function ordering(id: string, extra: Partial<OrderingQuestion> = {}): OrderingQuestion {
  return {
    id,
    section: 'grammar',
    level: 'N4',
    format: 'ordering',
    tokens: ['w', 'x', 'y', 'z'],
    ...extra,
  };
}

export function group(id: string, section: Section, questions: ChoiceQuestion[]): Group {
  return { id, section, level: 'N4', text: 'shared', questions };
}

export function set(id: string, questions: QuestionSet['questions'], groups: Group[] = []): QuestionSet {
  return { id, schema: 1, title: id, level: 'N4', defaultLanguage: 'en', questions, groups };
}
