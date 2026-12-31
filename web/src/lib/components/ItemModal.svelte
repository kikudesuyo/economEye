<script lang="ts">
	import { apiRequest } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import Input from '$lib/components/Input.svelte';
	import ItemChart from '$lib/components/ItemChart.svelte';
	import ListingHistory from '$lib/components/ListingHistory.svelte';
	import { formatYen } from '$lib/format';
	import { lastCheckedDay, latestBySource, listingDate, sourceLabel } from '$lib/item/listings';
	import { renameItemErrorMessage } from '$lib/messages';
	import { isValidName, parseTargetPrice } from '$lib/validation';
	import type { Item } from '$lib/types';

	type Props = {
		item: Item;
		onclose: () => void;
		onrenamed?: (item: Item) => void;
		ontargetsaved?: () => void;
		ondelete?: () => void;
		onpurchased?: (purchased: boolean) => void;
	};
	let { item, onclose, onrenamed, ontargetsaved, ondelete, onpurchased }: Props = $props();

	// 商品ごとに作り直されるので、初期値だけを使う
	// svelte-ignore state_referenced_locally
	let itemName = $state(item.item_name);
	let canEdit = $state(false);
	let confirmingDelete = $state(false);
	let error = $state('');
	// svelte-ignore state_referenced_locally
	let targetInput = $state(item.target_price === undefined ? '' : String(item.target_price));
	let targetSaved = $state(false);

	const listings = $derived(item.listings ?? []);
	const sellers = $derived(latestBySource(listings));
	const checked = $derived(lastCheckedDay(item));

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

	const saveTargetPrice = async (event: SubmitEvent) => {
		event.preventDefault();
		error = '';
		targetSaved = false;
		const price = parseTargetPrice(targetInput);
		if (price === undefined) {
			error = '目標価格は1円以上の整数で入力してください';
			return;
		}
		try {
			await apiRequest(`/api/items/${encodeURIComponent(String(item.id))}/target-price`, {
				method: 'PUT',
				body: { target_price: price }
			});
			targetSaved = true;
			ontargetsaved?.();
		} catch {
			error = '目標価格の保存に失敗しました';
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
		<div class="flex flex-col gap-4 overflow-y-auto p-4">
			<ErrorMessage message={error} />
			<p class="text-xs text-zinc-500">
				Duet が出品ページを見て記録した価格
				{checked ? `（最後の確認 ${checked}）` : '（まだ確認していません）'}
			</p>
			<form class="flex items-end gap-2" onsubmit={saveTargetPrice} novalidate>
				<label class="flex min-w-0 flex-1 flex-col gap-1 text-xs font-bold text-zinc-600">
					目標価格（円）
					<input
						bind:value={targetInput}
						oninput={() => (targetSaved = false)}
						inputmode="numeric"
						placeholder="未設定"
						class="rounded-xl border border-zinc-300 px-3 py-2 text-base font-normal text-zinc-900"
					/>
				</label>
				<button
					type="submit"
					class="rounded-xl bg-zinc-100 px-4 py-2 text-sm font-bold text-zinc-700 hover:bg-zinc-200"
				>
					{targetSaved ? '保存しました' : '目標を保存'}
				</button>
			</form>
			{#if sellers.length > 0}
				<ul class="grid grid-cols-2 gap-2 sm:grid-cols-4" aria-label="販売元ごとの最新価格">
					{#each sellers as s (s.source)}
						<li class="rounded-xl bg-zinc-50 p-3">
							<span class="block truncate text-xs font-bold text-zinc-600">
								{sourceLabel(s.source)}
							</span>
							<span class="block text-xl font-bold tabular-nums">{formatYen(s.price)}</span>
							<span class="block text-[11px] text-zinc-400">{listingDate(s)}</span>
						</li>
					{/each}
				</ul>
				{#if new Set(listings.map(listingDate)).size > 1}
					<ItemChart {listings} />
				{/if}
			{/if}
			<ListingHistory {listings} />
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
