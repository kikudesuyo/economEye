<script lang="ts">
	import Button from '$lib/components/Button.svelte';
	import { latestBySource, sourceLabel } from '$lib/item/listings';
	import { getPriceArray, getPriceValueOnDate } from '$lib/item/priceDataFormatter';
	import { displayPriceDiffMessage } from '$lib/item/priceDiffMessage';
	import type { Item } from '$lib/types';

	type Props = { item: Item; date: string; view: 'yahoo' | 'other'; onopen: () => void };
	let { item, date, view, onopen }: Props = $props();

	const price = $derived(getPriceValueOnDate(item, date));
	const sellers = $derived(latestBySource(item.listings ?? []));
</script>

<div
	class="flex flex-col gap-3 rounded-2xl border border-stone-200 bg-white p-4 shadow-sm transition hover:shadow-md"
	data-testid="item-card"
>
	<div class="flex gap-3">
		{#if item.image_url}
			<img src={item.image_url} alt="" class="h-28 w-20 shrink-0 rounded-md object-contain" />
		{:else}
			<div
				class="flex h-28 w-20 shrink-0 items-center justify-center rounded-md bg-stone-100 text-3xl"
				aria-hidden="true"
			>
				📦
			</div>
		{/if}
		<div class="flex min-w-0 flex-col gap-1">
			<p class="line-clamp-2 font-bold break-words">{item.item_name}</p>
			{#if view === 'yahoo'}
				<p class="text-xl font-bold">{price === null ? '価格なし' : `${price}円`}</p>
				<p class="text-xs text-stone-600">
					{displayPriceDiffMessage({ prices: getPriceArray(item), price })}
				</p>
			{:else if sellers.length > 0}
				<p class="text-xs text-stone-500">最安 {sourceLabel(sellers[0].source)}</p>
				<p class="text-xl font-bold">{sellers[0].price}円</p>
				{#if price !== null}
					<p class="text-xs text-stone-600">Yahoo!ショッピング {price}円</p>
				{/if}
			{:else}
				<p class="text-xs text-stone-500">記録はまだありません</p>
			{/if}
		</div>
	</div>
	{#if view === 'other' && sellers.length > 0}
		<ul class="flex flex-col gap-1 border-t border-stone-100 pt-2 text-sm">
			{#each sellers.slice(0, 4) as seller (seller.source)}
				<li class="flex justify-between gap-2">
					<span class="truncate text-stone-600">{sourceLabel(seller.source)}</span>
					<span class="font-bold">{seller.price}円</span>
				</li>
			{/each}
		</ul>
	{/if}
	<Button label="開く" onclick={onopen} class="mt-auto py-2" aria-label="{item.item_name}を開く" />
</div>
