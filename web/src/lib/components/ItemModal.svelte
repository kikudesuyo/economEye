<script lang="ts">
	import { apiRequest } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import Input from '$lib/components/Input.svelte';
	import ItemChart from '$lib/components/ItemChart.svelte';
	import ListingHistory from '$lib/components/ListingHistory.svelte';
	import PriceDiff from '$lib/components/PriceDiff.svelte';
	import Segmented from '$lib/components/Segmented.svelte';
	import { formatYen } from '$lib/format';
	import { latestBySource, sourceLabel } from '$lib/item/listings';
	import { formatAverage } from '$lib/item/calcValue';
	import { getPriceArray, getPriceValueOnDate } from '$lib/item/priceDataFormatter';
	import { renameItemErrorMessage } from '$lib/messages';
	import { isHttpUrl, isValidName } from '$lib/validation';
	import type { Item } from '$lib/types';

	type Props = {
		item: Item;
		date: string;
		view?: 'yahoo' | 'other';
		onclose: () => void;
		onrenamed?: (item: Item) => void;
		ondelete?: () => void;
		onpurchased?: (purchased: boolean) => void;
	};
	let { item, date, view = 'yahoo', onclose, onrenamed, ondelete, onpurchased }: Props = $props();

	// 商品ごとに作り直されるので、初期値だけを使う
	// svelte-ignore state_referenced_locally
	let itemName = $state(item.item_name);
	let canEdit = $state(false);
	let confirmingDelete = $state(false);
	let error = $state('');

	const todayPrice = $derived(getPriceValueOnDate(item, date));
	const listings = $derived(item.listings ?? []);
	const sellers = $derived(latestBySource(listings));
	// 開いた一覧の側を最初に出す。2 つの価格は同じ画面に混ぜない
	// svelte-ignore state_referenced_locally
	let side = $state<'yahoo' | 'other'>(view);
	const sides = [
		{ id: 'other', label: '中古・他店' },
		{ id: 'yahoo', label: 'Yahoo' }
	] as const;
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
	class="fixed inset-0 z-20 flex items-end justify-center bg-zinc-900/40 sm:items-center sm:p-6"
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
		class="flex max-h-[92dvh] w-full max-w-xl flex-col rounded-t-3xl bg-white outline-none sm:rounded-3xl lg:max-w-3xl"
	>
		<div class="flex items-start gap-3 p-4 pb-3">
			{#if item.image_url}
				<img src={item.image_url} class="size-14 shrink-0 rounded-xl object-contain" alt="" />
			{/if}
			<div class="min-w-0 flex-1">
				{#if canEdit}
					<div class="flex gap-2">
						<Input
							bind:value={itemName}
							class="min-w-0 flex-1"
							placeholder="商品名を入力してください"
							type="text"
							aria-label="商品名"
						/>
						<Button label="保存" onclick={saveItemName} />
					</div>
				{:else}
					<p class="font-bold break-words" data-testid="modal-item-name">{itemName}</p>
					<button
						type="button"
						class="text-xs text-zinc-500 underline"
						onclick={() => {
							canEdit = true;
						}}
					>
						編集
					</button>
				{/if}
			</div>
			<button
				type="button"
				onclick={onclose}
				aria-label="閉じる"
				class="size-8 shrink-0 rounded-full bg-zinc-100 text-zinc-500 hover:bg-zinc-200"
			>
				✕
			</button>
		</div>
		<div class="px-4">
			<Segmented options={sides} bind:value={side} label="価格の出どころ" />
		</div>
		<div class="flex flex-col gap-4 overflow-y-auto p-4">
			<ErrorMessage message={error} />
			{#if side === 'yahoo'}
				{#if item.prices.length === 0}
					<p class="py-8 text-center text-sm text-zinc-500">Yahoo の価格はありません</p>
				{:else}
					<div class="flex items-end justify-between gap-4">
						<div>
							<div class="text-xs text-zinc-500">今日は</div>
							<p class="text-4xl font-bold tabular-nums">
								{todayPrice === null ? '-' : formatYen(todayPrice)}
							</p>
						</div>
						<div class="text-right">
							<PriceDiff {prices} price={todayPrice} />
							<p class="mt-1 text-xs text-zinc-500">
								普段は {Number.isNaN(averagePrice) ? '-' : formatYen(averagePrice)}
							</p>
						</div>
					</div>
					<ItemChart prices={item.prices} />
				{/if}
				{#if isHttpUrl(item.url)}
					<!-- eslint-disable svelte/no-navigation-without-resolve -- 外部サイトへのリンク -->
					<a
						href={item.url}
						target="_blank"
						rel="noopener noreferrer"
						class="block rounded-xl bg-zinc-900 px-4 py-3 text-center text-sm font-bold text-white hover:bg-zinc-700"
					>
						購入
					</a>
					<!-- eslint-enable svelte/no-navigation-without-resolve -->
				{:else}
					<span
						role="button"
						aria-disabled="true"
						data-testid="buy-disabled"
						class="block cursor-not-allowed rounded-xl bg-zinc-100 px-4 py-3 text-center text-sm font-bold text-zinc-400"
					>
						購入先なし
					</span>
				{/if}
			{:else}
				{#if sellers.length > 0}
					<ul class="grid grid-cols-2 gap-2 sm:grid-cols-4" aria-label="販売元ごとの最新価格">
						{#each sellers as s (s.source)}
							<li class="rounded-xl bg-zinc-50 p-3">
								<span class="block truncate text-xs text-zinc-500">{sourceLabel(s.source)}</span>
								<span class="block text-xl font-bold tabular-nums">{formatYen(s.price)}</span>
							</li>
						{/each}
					</ul>
					{#if new Set(listings.map((l) => l.observed_at.slice(0, 10))).size > 1}
						<ItemChart prices={[]} {listings} />
					{/if}
				{/if}
				<ListingHistory {listings} />
			{/if}
			{#if onpurchased}
				<Button
					label={item.purchased ? '未購入に戻す' : '購入済みにする'}
					variant="secondary"
					onclick={() => onpurchased(!item.purchased)}
				/>
			{/if}
			{#if ondelete}
				{#if confirmingDelete}
					<div class="flex flex-col gap-2 rounded-xl bg-rose-50 p-3">
						<p class="text-sm font-bold">価格の記録も消えて、元に戻せません</p>
						<div class="grid grid-cols-2 gap-2">
							<Button
								label="やめる"
								variant="secondary"
								onclick={() => (confirmingDelete = false)}
							/>
							<Button label="削除する" onclick={ondelete} />
						</div>
					</div>
				{:else}
					<button
						type="button"
						class="self-center text-sm font-bold text-rose-600 underline"
						onclick={() => (confirmingDelete = true)}
					>
						この商品を削除
					</button>
				{/if}
			{/if}
		</div>
	</div>
</div>
