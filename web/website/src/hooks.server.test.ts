import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { handle, securityHeaders } from './hooks.server';

// A security review found that /admin could be shown inside another site's frame.
describe('security headers', () => {
  it('are sent with every response', async () => {
    const response = await handle({
      event: {} as never,
      resolve: async () => new Response('page'),
    });
    expect(response.headers.get('X-Frame-Options')).toBe('DENY');
    expect(response.headers.get('Referrer-Policy')).toBe('strict-origin-when-cross-origin');
  });

  it('match the ones Caddy sends in Docker', () => {
    const caddyfile = readFileSync('../../docker/prod/Caddyfile', 'utf8');
    for (const [name, value] of Object.entries(securityHeaders)) {
      expect(caddyfile).toContain(`${name} "${value}"`);
    }
    expect(caddyfile).toContain(`Content-Security-Policy "frame-ancestors 'none'"`);
  });
});
