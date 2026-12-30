import type { LayoutServerLoad } from './$types';
import type { User } from '$lib/types';

// ログイン状態は Cookie を API の /api/auth/me に転送して判定する
export const load: LayoutServerLoad = async ({ fetch }) => {
	let user: User | null = null;
	try {
		const response = await fetch('/api/auth/me');
		if (response.ok) {
			const body = (await response.json()) as { data?: User };
			user = body.data?.email ? { email: body.data.email } : null;
		}
	} catch {
		user = null;
	}
	return { user };
};
