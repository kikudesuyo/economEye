import type { PageServerLoad } from './$types';
import { sampleItems } from '$lib/data/sample';
import type { Item } from '$lib/types';

export const load: PageServerLoad = async ({ fetch, parent }) => {
	const { user } = await parent();
	if (!user) return { guest: true, items: sampleItems };

	let items: Item[] = [];
	try {
		const response = await fetch('/api/items');
		if (response.ok) {
			const body = (await response.json()) as { data_list?: Item[] };
			items = body.data_list ?? [];
		}
	} catch {
		items = [];
	}
	return { guest: false, items };
};
