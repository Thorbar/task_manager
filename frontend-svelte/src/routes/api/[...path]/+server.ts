import { env } from '$env/dynamic/private';
import { json, type RequestHandler } from '@sveltejs/kit';

// Same-origin API for both Vite and the production Node server.
// Only known API paths are forwarded. The destination comes from server configuration.
const forward: RequestHandler = async ({ request, params }) => {
  const path = params.path;
  if (!path || !/^(login|register|forgot-password|reset-password|tasks(?:\/\d+)?|user)$/.test(path)) {
    return json({ error: 'invalidData' }, { status: 404 });
  }
  try {
    const target = new URL('/api/' + path, env.API_TARGET || 'http://127.0.0.1:8080');
    const headers = new Headers();
    for (const name of ['authorization', 'content-type']) {
      const value = request.headers.get(name);
      if (value) headers.set(name, value);
    }
    const body = ['GET', 'HEAD'].includes(request.method) ? undefined : await request.text();
    if (body && new TextEncoder().encode(body).length > 64 * 1024) {
      return json({ error: 'invalidData' }, { status: 413 });
    }
    const response = await fetch(target, {
      method: request.method, headers, body, redirect: 'manual',
      signal: AbortSignal.timeout(35_000)
    });
    const output = new Headers({ 'cache-control': 'no-store' });
    const contentType = response.headers.get('content-type');
    if (contentType) output.set('content-type', contentType);
    return new Response(response.body, { status: response.status, headers: output });
  } catch {
    return json({ error: 'serverError' }, { status: 502 });
  }
};
export const GET = forward;
export const POST = forward;
export const PUT = forward;
export const DELETE = forward;
