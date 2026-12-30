<script lang="ts">
	import Button from '$lib/components/Button.svelte';
	import { getPriceArray, getPriceValueOnDate } from '$lib/item/priceDataFormatter';
	import { displayPriceDiffMessage } from '$lib/item/priceDiffMessage';
	import type { Item } from '$lib/types';

	type Props = { item: Item; date: string; onopen: () => void };
	let { item, date, onopen }: Props = $props();

	const price = $derived(getPriceValueOnDate(item, date));
</script>

<div
	class="flex flex-col items-center justify-between gap-2 rounded-md border-2 border-gray-300 p-3 hover:bg-gray-200"
	data-testid="item-card"
>
	<img src={item.image_url} alt="" class="w-3/5" />
	<div class="flex max-w-full flex-col items-center gap-1">
		<p class="max-w-full truncate font-bold">{item.item_name}</p>
		<p class="max-w-full truncate">{price === null ? '価格なし' : `${price}円`}</p>
		<div class="text-center text-xs sm:text-sm">
			{displayPriceDiffMessage({ prices: getPriceArray(item), price })}
		</div>
	</div>
	<Button label="開く" onclick={onopen} class="w-3/5 py-1" aria-label="{item.item_name}を開く" />
</div>
