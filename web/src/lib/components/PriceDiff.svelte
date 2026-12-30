<script lang="ts">
	import { displayPriceDiffMessage } from '$lib/item/priceDiffMessage';
	import type { ItemPriceValue } from '$lib/types';

	type Props = { prices: ItemPriceValue[]; price: ItemPriceValue };
	let { prices, price }: Props = $props();

	const message = $derived(displayPriceDiffMessage({ prices, price }));
</script>

<span
	class="inline-block rounded-full px-2 py-0.5 text-xs font-bold {message.endsWith('安い')
		? 'bg-emerald-50 text-emerald-700'
		: message.endsWith('高い')
			? 'bg-rose-50 text-rose-700'
			: 'bg-zinc-100 text-zinc-500'}"
>
	{message}
</span>
