import { describe, expect, it } from 'vitest';
import { classifyFocus, keyAction, type FocusInfo, type FocusKind } from './keys';

const press = (key: string, focus: FocusKind = 'none', mods: Partial<{ ctrlKey: boolean; altKey: boolean; metaKey: boolean }> = {}) =>
  keyAction({ key, ctrlKey: false, altKey: false, metaKey: false, ...mods }, focus);

describe('keyAction', () => {
  it('maps the SPEC bindings', () => {
    expect(press('1')).toEqual({ kind: 'pick', n: 1 });
    expect(press('8')).toEqual({ kind: 'pick', n: 8 });
    expect(press('0')).toEqual({ kind: 'unknown' });
    expect(press('Backspace')).toEqual({ kind: 'undo' });
    expect(press('ArrowLeft')).toEqual({ kind: 'prev' });
    expect(press('ArrowRight')).toEqual({ kind: 'next' });
    expect(press('Enter')).toEqual({ kind: 'enter' });
    expect(press(' ')).toEqual({ kind: 'audioToggle' });
    expect(press('r')).toEqual({ kind: 'audioRestart' });
    expect(press('R')).toEqual({ kind: 'audioRestart' });
    expect(press('Escape')).toEqual({ kind: 'abort' });
    expect(press('x')).toBeNull();
  });

  it('is inactive while a text field has focus', () => {
    for (const key of ['1', '0', 'Enter', ' ', 'Backspace', 'ArrowLeft', 'Escape']) {
      expect(press(key, 'text')).toBeNull();
    }
  });

  it('ignores keys with modifiers (browser shortcuts)', () => {
    expect(press('r', 'none', { ctrlKey: true })).toBeNull();
    expect(press('ArrowLeft', 'none', { altKey: true })).toBeNull();
    expect(press('1', 'none', { metaKey: true })).toBeNull();
  });

  it('lets focused buttons handle Enter and Space natively', () => {
    expect(press('Enter', 'control')).toBeNull();
    expect(press(' ', 'control')).toBeNull();
    expect(press('1', 'control')).toEqual({ kind: 'pick', n: 1 });
  });

  it('confirms with Enter on a focused answer button, Space picks it natively', () => {
    expect(press('Enter', 'answer')).toEqual({ kind: 'enter' });
    expect(press(' ', 'answer')).toBeNull();
  });
});

describe('classifyFocus', () => {
  const el = (tag: string, extra: Partial<FocusInfo> = {}): FocusInfo => ({
    tag,
    editable: false,
    answer: false,
    focusVisible: true,
    ...extra,
  });

  it('classifies text fields, answers, and controls', () => {
    expect(classifyFocus(null)).toBe('none');
    expect(classifyFocus(el('SECTION'))).toBe('none');
    for (const tag of ['INPUT', 'TEXTAREA', 'SELECT']) expect(classifyFocus(el(tag))).toBe('text');
    expect(classifyFocus(el('DIV', { editable: true }))).toBe('text');
    expect(classifyFocus(el('BUTTON', { answer: true }))).toBe('answer');
    expect(classifyFocus(el('BUTTON'))).toBe('control');
    expect(classifyFocus(el('A'))).toBe('control');
  });

  it('gives Enter to the session after a mouse click on a button (furigana toggle)', () => {
    const clicked = classifyFocus(el('BUTTON', { focusVisible: false }));
    expect(clicked).toBe('none');
    expect(keyAction({ key: 'Enter', ctrlKey: false, altKey: false, metaKey: false }, clicked)).toEqual({ kind: 'enter' });
  });

  it('keeps native Enter on a button reached by keyboard', () => {
    const tabbed = classifyFocus(el('BUTTON', { focusVisible: true }));
    expect(keyAction({ key: 'Enter', ctrlKey: false, altKey: false, metaKey: false }, tabbed)).toBeNull();
  });
});
