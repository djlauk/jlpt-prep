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
  | 'control'; // other button or link: Enter and Space activate it natively

export function focusKind(el: Element | null): FocusKind {
  if (!el) return 'none';
  if (el instanceof HTMLElement && el.isContentEditable) return 'text';
  const tag = el.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return 'text';
  if (tag === 'BUTTON' || tag === 'A' || tag === 'SUMMARY') {
    return el.hasAttribute('data-answer') ? 'answer' : 'control';
  }
  return 'none';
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
