// Builds the binary, copies the sample set, media, the N4 exam, and the sample verbs and adjectives into a temporary data
// directory, and starts the server on 127.0.0.1:4797. The real data/ is
// never touched. Returns the teardown: stop the server, delete the directory.
import { execFileSync, spawn } from 'node:child_process';
import { cp, mkdir, mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

export const PORT = 4797;
const STARTUP_MS = 30_000;

export default async function globalSetup() {
  const root = resolve(import.meta.dirname, '..', '..');
  const dir = await mkdtemp(join(tmpdir(), 'jlpt-e2e-'));
  const bin = join(dir, process.platform === 'win32' ? 'jlpt.exe' : 'jlpt');
  const data = join(dir, 'data');

  execFileSync('go', ['build', '-o', bin, './cmd/jlpt'], { cwd: root, stdio: 'inherit' });
  // Only the shipped set and exam: other files there are the user's and would change the tests.
  await mkdir(join(data, 'sets'), { recursive: true });
  await cp(join(root, 'data', 'sets', 'sample-n4.yaml'), join(data, 'sets', 'sample-n4.yaml'));
  await cp(join(root, 'data', 'media'), join(data, 'media'), { recursive: true });
  await mkdir(join(data, 'exams'), { recursive: true });
  await cp(join(root, 'data', 'exams', 'n4.yaml'), join(data, 'exams', 'n4.yaml'));
  await mkdir(join(data, 'verbs'), { recursive: true });
  await cp(join(root, 'data', 'verbs', 'sample-verbs.yaml'), join(data, 'verbs', 'sample-verbs.yaml'));
  await mkdir(join(data, 'adjectives'), { recursive: true });
  await cp(join(root, 'data', 'adjectives', 'sample-adjectives.yaml'), join(data, 'adjectives', 'sample-adjectives.yaml'));

  const server = spawn(bin, ['--data', data, '--port', String(PORT)], { stdio: ['ignore', 'ignore', 'inherit'] });
  const exited = new Promise((resolveExit) => server.once('exit', resolveExit));

  try {
    await waitForHealth(exited);
  } catch (err) {
    server.kill();
    await rm(dir, { recursive: true, force: true });
    throw err;
  }

  return async () => {
    if (server.exitCode === null) {
      server.kill();
      await exited;
    }
    await rm(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
  };
}

async function waitForHealth(exited) {
  let gone = false;
  void exited.then(() => (gone = true));
  const deadline = Date.now() + STARTUP_MS;
  while (Date.now() < deadline) {
    if (gone) throw new Error(`e2e server exited during startup (port ${PORT} in use?)`);
    try {
      const res = await fetch(`http://127.0.0.1:${PORT}/api/health`);
      if (res.ok) return;
    } catch {
      // not up yet
    }
    await new Promise((r) => setTimeout(r, 200));
  }
  throw new Error(`e2e server did not start within ${STARTUP_MS / 1000} s`);
}
