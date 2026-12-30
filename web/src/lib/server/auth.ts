import { error } from '@sveltejs/kit';
import type { User } from '$lib/types';

/** /api/auth/me の結果。401 だけを未ログインとし、それ以外の失敗は 503 にする */
export async function loadUser(fetchFn: typeof fetch): Promise<User | null> {
	let response: Response;
	try {
		response = await fetchFn('/api/auth/me');
	} catch {
		error(503, 'サーバーに接続できません');
	}
	if (response.status === 401) return null;
	if (!response.ok) error(503, 'サーバーに接続できません');
	const body = (await response.json().catch(() => null)) as { data?: User } | null;
	return body?.data?.email ? { email: body.data.email } : null;
}
