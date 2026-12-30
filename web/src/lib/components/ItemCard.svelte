<script lang="ts">
	import PriceDiff from '$lib/components/PriceDiff.svelte';
	import { formatYen } from '$lib/format';
	import { latestBySource, sourceLabel } from '$lib/item/listings';
	import { getPriceArray, getPriceValueOnDate } from '$lib/item/priceDataFormatter';
	import type { Item } from '$lib/types';

	type Props = {
		item: Item;
		date: string;
		view: 'yahoo' | 'other';
		/** 整理中は選択の切り替えになる */
		selected?: boolean;
		onopen: () => void;
	};
	let { item, date, view, selected, onopen }: Props = $props();

	const price = $derived(getPriceValueOnDate(item, date));
	const sellers = $derived(latestBySource(item.listings ?? []));
</script>

<button
	type="button"
	onclick={onopen}
	aria-label="{item.item_name}{selected === undefined ? 'を開く' : 'を選択'}"
	aria-pressed={selected}
	data-testid="item-card"
	class="flex w-full items-center gap-3 rounded-2xl bg-white p-3 text-left ring-1 ring-zinc-200 transition hover:ring-zinc-400 aria-pressed:bg-rose-50 aria-pressed:ring-2 aria-pressed:ring-rose-500"
>
	{#if selected !== undefined}
		<span
			class="flex size-5 shrink-0 items-center justify-center rounded-full text-xs font-bold {selected
				? 'bg-rose-600 text-white'
				: 'ring-1 ring-zinc-300'}"
			aria-hidden="true"
		>
			{selected ? '✓' : ''}
		</span>
	{/if}
	{#if item.image_url}
		<img src={item.image_url} alt="" class="size-16 shrink-0 rounded-xl object-contain" />
	{:else}
		<span
			class="flex size-16 shrink-0 items-center justify-center rounded-xl bg-zinc-100 text-2xl"
			aria-hidden="true"
		>
			📦
		</span>
	{/if}
	<span class="flex min-w-0 flex-1 flex-col gap-1">
		<span class="line-clamp-2 text-sm font-bold break-words">{item.item_name}</span>
		{#if view === 'yahoo'}
			<span><PriceDiff prices={getPriceArray(item)} {price} /></span>
		{:else if sellers.length > 0}
			<span class="truncate text-xs text-zinc-500">
				{sellers.map((s) => sourceLabel(s.source)).join(' / ')}
			</span>
		{/if}
	</span>
	<span class="shrink-0 text-right">
		{#if view === 'yahoo'}
			<span class="block text-lg font-bold tabular-nums">
				{price === null ? '価格なし' : formatYen(price)}
			</span>
		{:else if sellers.length > 0}
			<span class="block text-[11px] text-zinc-500">最安</span>
			<span class="block text-lg font-bold tabular-nums">{formatYen(sellers[0].price)}</span>
		{:else}
			<span class="block text-xs font-bold text-zinc-500">
				{item.checked_at ? '出品なし' : '未確認'}
			</span>
			{#if item.checked_at}
				<span class="block text-[11px] text-zinc-400">
					{Number(item.checked_at.slice(5, 7))}/{Number(item.checked_at.slice(8, 10))} 確認
				</span>
			{/if}
		{/if}
	</span>
</button>
