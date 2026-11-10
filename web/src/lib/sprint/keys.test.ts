import { describe, expect, it } from 'vitest';
import { keyAction, type FocusKind } from './keys';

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
