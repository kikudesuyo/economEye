import { redirect } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';

// 未ログインで /items と /items/new に来たら /login へ
export const load: LayoutServerLoad = async ({ parent }) => {
	const { user } = await parent();
	if (!user) redirect(303, '/login');
};
