import type { LayoutServerLoad } from './$types';
import { loadUser } from '$lib/server/auth';

// ログイン状態は Cookie を API の /api/auth/me に転送して判定する
export const load: LayoutServerLoad = async ({ fetch }) => {
	return { user: await loadUser(fetch) };
};
