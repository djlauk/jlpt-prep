import { message as msg, type Message } from '../i18n/i18n.svelte';
import { RepositoryError, type LoadProblem } from '../repository';

export interface ErrorInfo {
  /** Shown with i18n.m. */
  message: Message;
  /** For invalid changes: what the server found. */
  problems: LoadProblem[];
  /** The file changed in the meantime. */
  stale: boolean;
}

/** The server's message of a failed call, or the error text. */
export function serverMessage(err: unknown): string {
  return err instanceof RepositoryError ? (err.details.serverMessage ?? err.message) : String(err);
}

/** Turns a failed admin call into a message for the user. */
export function errorInfo(err: unknown): ErrorInfo {
  if (!(err instanceof RepositoryError)) return { message: msg('admin.error.unknown', { message: String(err) }), problems: [], stale: false };
  const server = err.details.serverMessage ?? err.message;
  switch (err.details.code) {
    case 'invalid':
      return { message: msg('admin.error.invalid'), problems: err.details.problems ?? [], stale: false };
    case 'revision':
      return { message: msg('admin.error.revision'), problems: [], stale: true };
    case 'stale':
      return { message: msg('admin.error.stale'), problems: [], stale: true };
    case 'read-only':
      return { message: msg('admin.error.readOnly', { message: server }), problems: [], stale: false };
    case 'not-found':
      return { message: msg('admin.error.notFound'), problems: [], stale: false };
    case 'exists':
      return { message: msg('admin.error.exists'), problems: [], stale: false };
    default:
      return { message: msg('admin.error.failed', { message: server }), problems: [], stale: false };
  }
}
