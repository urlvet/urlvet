import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import adapterAuto from '@sveltejs/adapter-auto';
import adapterStatic from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';

// SvelteKit allows its own inline scripts in the policy below, but not the one
// in app.html that sets dark mode before the page paints. Allow that one by its
// hash, worked out here so editing the script can't leave a stale value.
const appHtml = readFileSync(new URL('./src/app.html', import.meta.url), 'utf8');
const inlineScriptHashes = [...appHtml.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(
  ([, code]) => `sha256-${createHash('sha256').update(code).digest('base64')}` as const
);

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      preprocess: vitePreprocess(),
      // Docker builds set DOCKER_BUILD=1 → adapter-static (served by Caddy).
      // All other environments (Vercel, local dev) → adapter-auto.
      adapter:
        process.env.DOCKER_BUILD === '1' ? adapterStatic({ fallback: '200.html' }) : adapterAuto(),
      // Only the site's own scripts may run, and no other site may show it in a
      // frame. In Docker builds this becomes a <meta> tag, where browsers ignore
      // frame-ancestors, so docker/prod/Caddyfile sends that part as a header.
      csp: {
        directives: {
          'script-src': ['self', ...inlineScriptHashes],
          'object-src': ['none'],
          'base-uri': ['self'],
          'form-action': ['self'],
          'frame-ancestors': ['none'],
        },
      },
    }),
  ],
  test: {
    environment: 'jsdom',
    setupFiles: ['src/test/setup.ts'],
    include: ['src/**/*.{test,spec}.{js,ts}'],
  },
});
