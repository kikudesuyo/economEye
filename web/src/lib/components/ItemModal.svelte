<script lang="ts">
	import { apiRequest } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import Input from '$lib/components/Input.svelte';
	import ItemChart from '$lib/components/ItemChart.svelte';
	import ListingHistory from '$lib/components/ListingHistory.svelte';
	import { formatAverage } from '$lib/item/calcValue';
	import { getPriceArray, getPriceValueOnDate } from '$lib/item/priceDataFormatter';
	import { displayPriceDiffMessage } from '$lib/item/priceDiffMessage';
	import { renameItemErrorMessage } from '$lib/messages';
	import { isHttpUrl, isValidName } from '$lib/validation';
	import type { Item } from '$lib/types';

	type Props = {
		item: Item;
		date: string;
		onclose: () => void;
		onrenamed?: (item: Item) => void;
	};
	let { item, date, onclose, onrenamed }: Props = $props();

	// 商品ごとに作り直されるので、初期値だけを使う
	// svelte-ignore state_referenced_locally
	let itemName = $state(item.item_name);
	let canEdit = $state(false);
	let error = $state('');

	const todayPrice = $derived(getPriceValueOnDate(item, date));
	const prices = $derived(getPriceArray(item));
	const averagePrice = $derived(formatAverage(prices));

	const saveItemName = async () => {
		error = '';
		if (!isValidName(itemName)) {
			error = '商品名を入力してください';
			return;
		}
		try {
			const { data } = await apiRequest<Item>(`/api/items/${encodeURIComponent(String(item.id))}`, {
				method: 'PATCH',
				body: { item_name: itemName.trim() }
			});
			if (data) {
				itemName = data.item_name;
				onrenamed?.(data);
			}
			canEdit = false;
		} catch (e) {
			error = renameItemErrorMessage(e);
		}
	};

	const onkeydown = (event: KeyboardEvent) => {
		if (event.key === 'Escape') onclose();
	};

	let dialog: HTMLDivElement;
	$effect(() => {
		dialog.focus();
		document.body.style.overflow = 'hidden';
		return () => {
			document.body.style.overflow = '';
		};
	});
</script>

<svelte:window {onkeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
	class="fixed inset-0 z-20 flex items-start justify-center overflow-y-auto bg-black/50"
	onclick={(event) => {
		if (event.target === event.currentTarget) onclose();
	}}
>
	<div
		bind:this={dialog}
		role="dialog"
		aria-modal="true"
		aria-label="{item.item_name}の価格"
		tabindex="-1"
		class="my-12 flex w-11/12 max-w-3xl flex-col justify-between gap-4 rounded-3xl bg-white p-4 outline-none"
	>
		<div class="flex flex-col gap-4">
			<div class="flex flex-wrap items-center justify-between gap-2 border-b-2 border-stone-300">
				{#if item.image_url}
					<img src={item.image_url} class="size-28 object-contain" alt="" />
				{/if}
				<div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-none">
					{#if canEdit}
						<div class="flex flex-col gap-2 sm:flex-row">
							<Input
								bind:value={itemName}
								label="✎"
								class="items-center text-xl sm:text-3xl"
								placeholder="商品名を入力してください"
								type="text"
								aria-label="商品名"
							/>
							<Button label="保存" onclick={saveItemName} />
						</div>
					{:else}
						<div class="flex items-center gap-4">
							<p class="min-w-0 text-xl break-words sm:text-3xl" data-testid="modal-item-name">
								{itemName}
							</p>
							<Button
								label="編集"
								onclick={() => {
									canEdit = true;
								}}
							/>
						</div>
					{/if}
				</div>
			</div>
			<ErrorMessage message={error} />
			{#if item.prices.length > 0}
				<div class="flex flex-1 flex-col items-center justify-around gap-2">
					<div class="flex items-end gap-8">
						<div>
							<div>今日は</div>
							<p class="text-3xl sm:text-5xl">{todayPrice === null ? '-' : `${todayPrice}円`}</p>
						</div>
						<div>
							<div>普段は</div>
							<p class="text-2xl sm:text-4xl">
								{Number.isNaN(averagePrice) ? '-' : `${averagePrice}円`}
							</p>
						</div>
					</div>
					<div class="text-xl sm:text-3xl">
						{displayPriceDiffMessage({ prices, price: todayPrice })}
					</div>
				</div>
			{/if}
			<ItemChart prices={item.prices} listings={item.listings ?? []} />
			<ListingHistory listings={item.listings ?? []} />
		</div>
		<div class="flex flex-row justify-around">
			<Button class="w-2/5" label="閉じる" onclick={onclose} />
			{#if isHttpUrl(item.url)}
				<!-- eslint-disable svelte/no-navigation-without-resolve -- 外部サイトへのリンク -->
				<a
					href={item.url}
					target="_blank"
					rel="noopener noreferrer"
					class="block w-2/5 rounded-2xl bg-orange-200 px-4 py-3 text-center font-bold hover:bg-orange-300"
				>
					購入
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			{:else}
				<span
					role="button"
					aria-disabled="true"
					data-testid="buy-disabled"
					class="block w-2/5 cursor-not-allowed rounded-2xl bg-stone-200 px-4 py-3 text-center font-bold text-stone-500"
				>
					購入先なし
				</span>
			{/if}
		</div>
	</div>
</div>
