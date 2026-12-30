import type { Handle } from '@sveltejs/kit';
import { API_ORIGIN, LOCAL_API_ORIGIN } from '$lib/server/api-origin';
import { proxyToApi } from '$lib/server/proxy';

export const handle: Handle = async ({ event, resolve }) => {
	if (event.url.pathname === '/api' || event.url.pathname.startsWith('/api/')) {
		const origin = import.meta.env.DEV ? LOCAL_API_ORIGIN : API_ORIGIN;
		try {
			return await proxyToApi(event.request, event.url, origin);
		} catch {
			return new Response(JSON.stringify({ error: { code: 'upstream_error' }, meta: {} }), {
				status: 502,
				headers: { 'content-type': 'application/json' }
			});
		}
	}
	return resolve(event);
};
