import { i18n } from '../i18n/i18n.svelte';
import { RepositoryError, type LoadProblem } from '../repository';

export interface ErrorInfo {
  message: string;
  /** For invalid changes: what the server found. */
  problems: LoadProblem[];
  /** The file changed in the meantime. */
  stale: boolean;
}

/** Turns a failed admin call into a message for the user. */
export function errorInfo(err: unknown): ErrorInfo {
  if (!(err instanceof RepositoryError)) return { message: i18n.t('admin.error.unknown', { message: String(err) }), problems: [], stale: false };
  const server = err.details.serverMessage ?? err.message;
  switch (err.details.code) {
    case 'invalid':
      return { message: i18n.t('admin.error.invalid'), problems: err.details.problems ?? [], stale: false };
    case 'revision':
      return { message: i18n.t('admin.error.revision'), problems: [], stale: true };
    case 'read-only':
      return { message: i18n.t('admin.error.readOnly', { message: server }), problems: [], stale: false };
    case 'not-found':
      return { message: i18n.t('admin.error.notFound'), problems: [], stale: false };
    case 'exists':
      return { message: i18n.t('admin.error.exists'), problems: [], stale: false };
    default:
      return { message: i18n.t('admin.error.failed', { message: server }), problems: [], stale: false };
  }
}
