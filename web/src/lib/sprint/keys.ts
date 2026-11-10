// Keyboard bindings of a session (SPEC section 13). Pure mapping, so it is
// testable without a DOM; the page describes the event target.

export type KeyAction =
  | { kind: 'pick'; n: number } // option 1-4 or token 1-8 (display position)
  | { kind: 'unknown' }
  | { kind: 'undo' }
  | { kind: 'prev' }
  | { kind: 'next' }
  | { kind: 'enter' }
  | { kind: 'audioToggle' }
  | { kind: 'audioRestart' }
  | { kind: 'abort' };

export interface KeyInput {
  key: string;
  ctrlKey: boolean;
  altKey: boolean;
  metaKey: boolean;
}

/** What the focused element is, as far as shortcuts care. */
export type FocusKind =
  | 'none' // body, question area, or other non-interactive element
  | 'text' // input, textarea, select, contenteditable: no shortcuts at all
  | 'answer' // option or token button: Enter confirms, Space picks it natively
  | 'control'; // other button or link reached by keyboard: Enter and Space activate it natively

/** The parts of the focused element that matter for shortcuts. */
export interface FocusInfo {
  tag: string;
  editable: boolean;
  answer: boolean;
  /** Focus ring shown: reached by keyboard, not by a mouse click. */
  focusVisible: boolean;
}

export function describeFocus(el: Element | null): FocusInfo | null {
  if (!el) return null;
  return {
    tag: el.tagName,
    editable: el instanceof HTMLElement && el.isContentEditable,
    answer: el.hasAttribute('data-answer'),
    focusVisible: el.matches(':focus-visible'),
  };
}

/**
 * A button or link keeps Enter and Space only when it was reached by
 * keyboard. After a mouse click it still has focus, but the user expects
 * the session shortcuts (Enter would otherwise click it again).
 */
export function classifyFocus(f: FocusInfo | null): FocusKind {
  if (!f) return 'none';
  if (f.editable || f.tag === 'INPUT' || f.tag === 'TEXTAREA' || f.tag === 'SELECT') return 'text';
  if (f.tag === 'BUTTON' || f.tag === 'A' || f.tag === 'SUMMARY') {
    if (f.answer) return 'answer';
    return f.focusVisible ? 'control' : 'none';
  }
  return 'none';
}

export function focusKind(el: Element | null): FocusKind {
  return classifyFocus(describeFocus(el));
}

/** Maps a key press to a session action, or null to leave it to the browser. */
export function keyAction(e: KeyInput, focus: FocusKind): KeyAction | null {
  if (e.ctrlKey || e.altKey || e.metaKey || focus === 'text') return null;
  if (/^[1-9]$/.test(e.key)) return { kind: 'pick', n: Number(e.key) };
  switch (e.key) {
    case '0':
      return { kind: 'unknown' };
    case 'Backspace':
      return { kind: 'undo' };
    case 'ArrowLeft':
      return { kind: 'prev' };
    case 'ArrowRight':
      return { kind: 'next' };
    case 'Enter':
      return focus === 'control' ? null : { kind: 'enter' };
    case ' ':
      return focus === 'none' ? { kind: 'audioToggle' } : null;
    case 'r':
    case 'R':
      return { kind: 'audioRestart' };
    case 'Escape':
      return { kind: 'abort' };
    default:
      return null;
  }
}
