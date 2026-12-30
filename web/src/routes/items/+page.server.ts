import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Item } from '$lib/types';

export const load: PageServerLoad = async ({ fetch }) => {
	const response = await fetch('/api/items');
	if (response.status === 401) redirect(303, '/login');
	if (!response.ok) return { items: [] as Item[], failed: true };
	const body = (await response.json()) as { data_list?: Item[] };
	return { items: body.data_list ?? [], failed: false };
};
