<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import ItemCard from '$lib/components/ItemCard.svelte';
	import { ApiError, apiRequest } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import ItemModal from '$lib/components/ItemModal.svelte';
	import { isOtherItem, isYahooItem } from '$lib/item/listings';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import Segmented from '$lib/components/Segmented.svelte';
	import Main from '$lib/components/Main.svelte';
	import { today } from '$lib/timeUtils';
	import type { Item } from '$lib/types';

	let { data } = $props();

	let selectedId = $state<Item['id'] | null>(null);
	// 商品名を変更した結果を一覧にも反映する
	let renamed = $state<Record<string, string>>({});

	const items = $derived(
		data.items.map((item) => ({ ...item, item_name: renamed[String(item.id)] ?? item.item_name }))
	);
	const selected = $derived(items.find((item) => item.id === selectedId) ?? null);
	const date = $derived(today());

	// 技術書の中古が主なので、中古・他店を最初に出す
	let tab = $state<'other' | 'yahoo' | 'purchased'>(
		page.url.searchParams.get('tab') === 'yahoo' ? 'yahoo' : 'other'
	);
	const tabs = [
		{ id: 'other', label: '中古・他店' },
		{ id: 'yahoo', label: 'Yahoo' },
		{ id: 'purchased', label: '購入済み' }
	] as const;
	const view = $derived(tab === 'yahoo' ? 'yahoo' : 'other');
	const shown = $derived(
		items.filter((item) =>
			tab === 'purchased'
				? item.purchased
				: !item.purchased && (tab === 'yahoo' ? isYahooItem(item) : isOtherItem(item))
		)
	);

	// 整理: まとめて選んで削除する
	let organizing = $state(false);
	let chosen = $state<Item['id'][]>([]);
	let confirming = $state(false);
	let deleting = $state(false);
	let deleteFailed = $state(false);
	let purchaseError = $state('');

	const stopOrganizing = () => {
		organizing = false;
		chosen = [];
		confirming = false;
	};
	const toggle = (id: Item['id']) => {
		chosen = chosen.includes(id) ? chosen.filter((c) => c !== id) : [...chosen, id];
		confirming = false;
	};
	const setPurchased = async (id: Item['id'], purchased: boolean) => {
		purchaseError = '';
		try {
			await apiRequest(`/api/items/${encodeURIComponent(String(id))}/purchased`, {
				method: 'PUT',
				body: { purchased }
			});
			selectedId = null;
		} catch (e) {
			purchaseError =
				e instanceof ApiError && e.code === 'item_limit'
					? '登録数の上限のため戻せません'
					: '変更に失敗しました、時間をおいてもう一度お試しください';
			selectedId = null;
		}
		await invalidateAll();
	};

	const remove = async (ids: Item['id'][]) => {
		deleting = true;
		deleteFailed = false;
		try {
			for (const id of ids) {
				await apiRequest(`/api/items/${encodeURIComponent(String(id))}`, { method: 'DELETE' });
			}
			stopOrganizing();
			selectedId = null;
		} catch {
			deleteFailed = true;
		} finally {
			await invalidateAll();
			chosen = chosen.filter((id) => items.some((i) => i.id === id));
			deleting = false;
		}
	};
</script>

<svelte:head><title>商品一覧 | economEye</title></svelte:head>

<Main class="gap-4">
	{#if data.failed}
		<ErrorMessage message="商品の取得に失敗しました、時間をおいてもう一度お試しください" />
	{/if}
	{#if deleteFailed}
		<ErrorMessage message="削除に失敗しました、時間をおいてもう一度お試しください" />
	{/if}
	<ErrorMessage message={purchaseError} />
	<div class="w-full sm:max-w-md">
		<Segmented
			options={tabs}
			bind:value={() => tab, (v) => ((tab = v), stopOrganizing())}
			label="一覧の種類"
		/>
	</div>
	<div class="flex items-center justify-between text-sm">
		<span class="text-zinc-500">{shown.length}件</span>
		{#if items.length > 0}
			<button
				type="button"
				class="font-bold text-zinc-600 underline"
				onclick={() => (organizing ? stopOrganizing() : (organizing = true))}
			>
				{organizing ? '完了' : '整理'}
			</button>
		{/if}
	</div>
	<div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3 lg:gap-3">
		{#each shown as item (item.id)}
			<ItemCard
				{item}
				{date}
				{view}
				selected={organizing ? chosen.includes(item.id) : undefined}
				onopen={() => (organizing ? toggle(item.id) : (selectedId = item.id))}
			/>
		{/each}
		{#if shown.length === 0}
			<p class="col-span-full py-10 text-center text-sm text-zinc-500">
				{tab === 'yahoo'
					? '商品が登録されていません'
					: tab === 'other'
						? '記録はまだありません'
						: '購入済みの商品はありません'}
			</p>
		{/if}
		{#if tab !== 'purchased' && !organizing}
			<a
				href={resolve('/items/new')}
				class="flex min-h-14 items-center justify-center rounded-2xl border border-dashed border-zinc-300 py-4 text-sm font-bold text-zinc-600 hover:bg-white"
			>
				＋ 商品登録
			</a>
		{/if}
	</div>
	{#if organizing && chosen.length > 0}
		<div
			class="sticky bottom-3 mx-auto flex w-full max-w-xl items-center gap-2 rounded-2xl bg-white p-3 shadow-lg ring-1 ring-zinc-200"
		>
			{#if confirming}
				<p class="flex-1 text-sm font-bold">価格の記録も消えて、元に戻せません</p>
				<Button label="やめる" variant="secondary" onclick={() => (confirming = false)} />
				<Button label="削除する" disabled={deleting} onclick={() => remove(chosen)} />
			{:else}
				<p class="flex-1 text-sm font-bold">{chosen.length}件を選択中</p>
				<Button label="削除" onclick={() => (confirming = true)} />
			{/if}
		</div>
	{/if}
</Main>

{#if selected}
	<ItemModal
		item={selected}
		{view}
		onpurchased={(purchased) => setPurchased(selected.id, purchased)}
		{date}
		ondelete={() => remove([selected.id])}
		onclose={() => (selectedId = null)}
		onrenamed={(saved) => (renamed[String(saved.id)] = saved.item_name)}
	/>
{/if}
