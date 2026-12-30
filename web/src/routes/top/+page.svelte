<script lang="ts">
	import LinkButton from '$lib/components/LinkButton.svelte';
	import Main from '$lib/components/Main.svelte';
	import PriceDiff from '$lib/components/PriceDiff.svelte';
	import { formatYen } from '$lib/format';
	import { formatAverage } from '$lib/item/calcValue';
	import { getPriceArray, getPriceValueOnDate, latestDate } from '$lib/item/priceDataFormatter';
	import { today } from '$lib/timeUtils';

	let { data } = $props();

	// ゲストのサンプルは古い日付なので、最後の日付を今日として扱う
	const dateOf = (item: (typeof data.items)[number]) =>
		data.guest ? (latestDate(item) ?? today()) : today();

	const recommended = $derived(
		data.items.filter((item) => {
			const todayValue = getPriceValueOnDate(item, dateOf(item));
			if (item.purchased || todayValue === null) return false;
			return todayValue < formatAverage(getPriceArray(item));
		})
	);
</script>

<svelte:head><title>トップ | economEye</title></svelte:head>

<Main class="gap-4">
	<h2 class="text-lg font-bold">おすすめ</h2>
	{#if data.items.length === 0}
		<p class="py-8 text-center text-sm text-zinc-500">商品が登録されていません</p>
	{:else if recommended.length === 0}
		<p class="py-8 text-center text-sm text-zinc-500">おすすめ商品はありません</p>
	{/if}
	<div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3 lg:gap-3">
		{#each recommended as item (item.id)}
			{const price = $derived(getPriceValueOnDate(item, dateOf(item)))}
			<div
				class="flex min-w-0 items-center justify-between gap-3 rounded-2xl bg-white p-4 ring-1 ring-zinc-200"
				data-testid="recommended-item"
			>
				<div class="flex min-w-0 flex-col items-start gap-1">
					<p class="max-w-full truncate text-sm font-bold">{item.item_name}</p>
					<PriceDiff prices={getPriceArray(item)} {price} />
				</div>
				{#if price !== null}
					<p class="shrink-0 text-lg font-bold tabular-nums">{formatYen(price)}</p>
				{/if}
			</div>
		{/each}
	</div>
	<div class="mt-4 grid w-full max-w-md grid-cols-2 gap-2 self-center">
		<LinkButton label="商品登録ページ" href="/items/new" />
		<LinkButton label="商品一覧ページ" href="/items" />
	</div>
</Main>
