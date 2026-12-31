import { env } from '$env/dynamic/private';

/** @type {import('@sveltejs/kit').Handle} */
export async function handle({ event, resolve }) {
	if (event.url.pathname.startsWith('/api/')) {
		const backendBase = (env.BACKEND_URL || 'http://localhost:4040').replace(/\/+$/, '');
		const target = `${backendBase}${event.url.pathname}${event.url.search}`;

		const headers = new Headers(event.request.headers);
		headers.delete('host');
		headers.delete('connection');
		if (!headers.has('x-forwarded-for')) {
			try {
				headers.set('x-forwarded-for', event.getClientAddress());
			} catch {
				// ignore if client address is unavailable
			}
		}

		/** @type {RequestInit} */
		const init = {
			method: event.request.method,
			headers
		};

		if (event.request.method !== 'GET' && event.request.method !== 'HEAD') {
			init.body = await event.request.arrayBuffer();
		}

		try {
			const resp = await fetch(target, init);
			const respHeaders = new Headers(resp.headers);
			respHeaders.delete('content-encoding');
			respHeaders.delete('transfer-encoding');

			return new Response(resp.body, {
				status: resp.status,
				statusText: resp.statusText,
				headers: respHeaders
			});
		} catch (err) {
			return new Response(
				JSON.stringify({ error: 'Сервер API тимчасово недоступний. Перевірте підключення до бекенду.' }),
				{
					status: 502,
					headers: { 'Content-Type': 'application/json; charset=utf-8' }
				}
			);
		}
	}

	return resolve(event);
}
