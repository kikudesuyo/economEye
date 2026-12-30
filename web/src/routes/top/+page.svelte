<script lang="ts">
	import LinkButton from '$lib/components/LinkButton.svelte';
	import Main from '$lib/components/Main.svelte';
	import { formatAverage } from '$lib/item/calcValue';
	import { getPriceArray, getPriceValueOnDate, latestDate } from '$lib/item/priceDataFormatter';
	import { displayPriceDiffMessage } from '$lib/item/priceDiffMessage';
	import { today } from '$lib/timeUtils';

	let { data } = $props();

	// ゲストのサンプルは古い日付なので、最後の日付を今日として扱う
	const dateOf = (item: (typeof data.items)[number]) =>
		data.guest ? (latestDate(item) ?? today()) : today();

	const recommended = $derived(
		data.items.filter((item) => {
			const todayValue = getPriceValueOnDate(item, dateOf(item));
			if (todayValue === null) return false;
			return todayValue < formatAverage(getPriceArray(item));
		})
	);
</script>

<svelte:head><title>トップ | economEye</title></svelte:head>

<Main class="mt-4">
	<div class="flex flex-col gap-6">
		<div>
			<h2 class="text-2xl font-bold">おすすめ</h2>
			<div class="flex flex-col gap-4 rounded-sm border-2 border-gray-300 p-5 shadow-md">
				{#if data.items.length === 0}
					<div class="flex flex-col items-center">
						<p>商品が登録されていません</p>
						<p>商品登録ページで登録しましょう!</p>
					</div>
				{:else if recommended.length === 0}
					<div class="flex flex-col items-center gap-4">
						<p>おすすめ商品はありません</p>
						<p>商品登録をして安くなるまで待ちましょう</p>
					</div>
				{/if}
				{#each recommended as item (item.id)}
					<div class="flex justify-center gap-8" data-testid="recommended-item">
						<p>{item.item_name}</p>
						<p>
							{displayPriceDiffMessage({
								prices: getPriceArray(item),
								price: getPriceValueOnDate(item, dateOf(item))
							})}
						</p>
					</div>
				{/each}
			</div>
		</div>
		<div>
			<h1 class="text-2xl font-bold">お知らせ</h1>
			<div class="rounded-sm border-2 border-gray-300 p-5 shadow-md">
				<ul class="flex list-disc flex-col gap-4 pl-5">
					<li>2024年6月10日 デザインが良くなりました</li>
					<li>2024年7月11日 ローディング時間が短くなりました</li>
				</ul>
			</div>
		</div>
		<div class="mt-14 flex flex-col gap-6 md:gap-12">
			<LinkButton
				label="商品登録ページ"
				href="/items/new"
				class="mx-auto w-3/5 md:w-2/5 md:p-5 md:text-xl"
			/>
			<LinkButton
				label="商品一覧ページ"
				href="/items"
				class="mx-auto w-3/5 md:w-2/5 md:p-5 md:text-xl"
			/>
		</div>
	</div>
</Main>
