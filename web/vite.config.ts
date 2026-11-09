import { loadEnv } from 'vite';
import { defineConfig } from 'vitest/config';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig(({ mode }) => {
  // Backend port for the dev proxy. Matches the Go default (4747) unless
  // JLPT_PORT is set. Not exposed to client code (envPrefix stays VITE_).
  const backendPort = loadEnv(mode, '.', 'JLPT_')['JLPT_PORT'] || '4747';

  return {
    plugins: [svelte()],
    // Relative asset paths: no assumptions about hosting.
    base: './',
    server: {
      host: '127.0.0.1',
      port: 5173,
      strictPort: true,
      proxy: {
        '/api': `http://127.0.0.1:${backendPort}`,
      },
    },
    preview: {
      host: '127.0.0.1',
    },
    build: {
      // Embedded into the Go binary by internal/webui.
      outDir: '../internal/webui/dist',
      emptyOutDir: true,
    },
    test: {
      include: ['src/**/*.test.ts'],
      // Let tests read token CSS as text (?raw); other CSS stays stubbed.
      css: { include: [/tokens\.css/] },
    },
  };
});
