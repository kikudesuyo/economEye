import { redirect } from '@sveltejs/kit';

// 以前のトップ (Yahoo のおすすめ) は一覧へ
export const GET = () => redirect(303, '/items');
