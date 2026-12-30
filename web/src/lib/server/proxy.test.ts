import { describe, expect, it, vi } from 'vitest';
import { proxyToApi } from '$lib/server/proxy';

describe('proxyToApi', () => {
	it('メソッド、本文、Cookie、X-Forwarded-Proto を通し、Set-Cookie を返す', async () => {
		const upstream = new Headers({
			'content-type': 'application/json',
			'content-encoding': 'gzip'
		});
		upstream.append('set-cookie', 'economeye_session=abc; Path=/; HttpOnly');
		upstream.append('set-cookie', 'other=1; Path=/');
		const forward = vi.fn(
			async () => new Response('{"ok":true}', { status: 201, headers: upstream })
		);

		const url = new URL('https://economeye.kikudesuyo.dev/api/auth/login?x=1');
		const request = new Request(url, {
			method: 'POST',
			headers: {
				cookie: 'economeye_session=old',
				host: 'economeye.kikudesuyo.dev',
				'x-forwarded-proto': 'http'
			},
			body: '{"a":1}'
		});
		const response = await proxyToApi(
			request,
			url,
			'https://api.example.test',
			forward as unknown as typeof fetch
		);

		const [target, init] = forward.mock.calls[0] as unknown as [URL, RequestInit];
		expect(String(target)).toBe('https://api.example.test/api/auth/login?x=1');
		expect(init.method).toBe('POST');
		const headers = init.headers as Headers;
		expect(headers.get('cookie')).toBe('economeye_session=old');
		expect(headers.get('x-forwarded-proto')).toBe('https');
		expect(headers.has('host')).toBe(false);
		expect(response.status).toBe(201);
		expect(response.headers.getSetCookie()).toHaveLength(2);
		expect(response.headers.has('content-encoding')).toBe(false);
		expect(await response.text()).toBe('{"ok":true}');
	});

	it('GET では本文を送らない', async () => {
		const forward = vi.fn(async () => new Response('{}'));
		const url = new URL('http://localhost:5173/api/items');
		await proxyToApi(
			new Request(url),
			url,
			'http://localhost:8080',
			forward as unknown as typeof fetch
		);
		const [, init] = forward.mock.calls[0] as unknown as [URL, RequestInit];
		expect(init.body).toBeUndefined();
		expect((init.headers as Headers).get('x-forwarded-proto')).toBe('http');
	});
});
