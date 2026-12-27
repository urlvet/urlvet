import type { Handle } from '@sveltejs/kit/hooks';

// Sent with every page. The content security policy is set in vite.config.ts.
// Docker builds are static files, so docker/prod/Caddyfile repeats these.
export const securityHeaders = {
  // Stops other sites from showing url.vet (the admin page above all) inside a
  // hidden frame and tricking someone into clicking it.
  'X-Frame-Options': 'DENY',
  'X-Content-Type-Options': 'nosniff',
  // Result pages have the scanned link in their address; other sites only get
  // to see "https://url.vet/".
  'Referrer-Policy': 'strict-origin-when-cross-origin',
  'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
};

export const handle: Handle = async ({ event, resolve }) => {
  const response = await resolve(event);
  for (const [name, value] of Object.entries(securityHeaders)) {
    response.headers.set(name, value);
  }
  return response;
};
