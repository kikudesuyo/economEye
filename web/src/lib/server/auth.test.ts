import { describe, expect, it, vi } from 'vitest';
import { loadUser } from '$lib/server/auth';

const status = (e: unknown) => (e as { status?: number }).status;

describe('loadUser', () => {
	it('200 ならユーザーを返す', async () => {
		const f = vi.fn(async () => Response.json({ data: { email: 'a@example.com' } }));
		expect(await loadUser(f as unknown as typeof fetch)).toEqual({ email: 'a@example.com' });
	});
	it('401 だけを未ログインにする', async () => {
		const f = vi.fn(async () => new Response('{}', { status: 401 }));
		expect(await loadUser(f as unknown as typeof fetch)).toBeNull();
	});
	it('5xx は 503 を投げる', async () => {
		for (const code of [500, 502, 503]) {
			const f = vi.fn(async () => new Response('{}', { status: code }));
			const err = await loadUser(f as unknown as typeof fetch).catch((e) => e);
			expect(status(err)).toBe(503);
		}
	});
	it('ネットワークエラーは 503 を投げる', async () => {
		const f = vi.fn(async () => {
			throw new TypeError('fetch failed');
		});
		const err = await loadUser(f as unknown as typeof fetch).catch((e) => e);
		expect(status(err)).toBe(503);
	});
});
