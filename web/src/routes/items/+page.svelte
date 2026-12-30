<script lang="ts">
	import { resolve } from '$app/paths';
	import ItemCard from '$lib/components/ItemCard.svelte';
	import ItemModal from '$lib/components/ItemModal.svelte';
	import { isOtherItem, isYahooItem } from '$lib/item/listings';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import LinkButton from '$lib/components/LinkButton.svelte';
	import Main from '$lib/components/Main.svelte';
	import { today } from '$lib/timeUtils';
	import type { Item } from '$lib/types';
	import plus from '$lib/assets/plus.svg';

	let { data } = $props();

	let selectedId = $state<Item['id'] | null>(null);
	// 商品名を変更した結果を一覧にも反映する
	let renamed = $state<Record<string, string>>({});

	const items = $derived(
		data.items.map((item) => ({ ...item, item_name: renamed[String(item.id)] ?? item.item_name }))
	);
	const selected = $derived(items.find((item) => item.id === selectedId) ?? null);
	const date = $derived(today());

	let tab = $state<'yahoo' | 'other'>('yahoo');
	const tabs = [
		{ id: 'yahoo', label: 'Yahoo' },
		{ id: 'other', label: 'ほかの販売元' }
	] as const;
	const shown = $derived(items.filter(tab === 'yahoo' ? isYahooItem : isOtherItem));
</script>

<svelte:head><title>商品一覧 | economEye</title></svelte:head>

<Main class="my-8 gap-8">
	{#if data.failed}
		<ErrorMessage message="商品の取得に失敗しました、時間をおいてもう一度お試しください" />
	{/if}
	<div class="flex gap-2">
		{#each tabs as t (t.id)}
			<button
				type="button"
				aria-pressed={tab === t.id}
				onclick={() => (tab = t.id)}
				class="flex-1 rounded-full border border-stone-300 px-3 py-2 text-sm font-bold aria-pressed:bg-stone-800 aria-pressed:text-white"
			>
				{t.label}
			</button>
		{/each}
	</div>
	<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
		{#each shown as item (item.id)}
			<ItemCard {item} {date} view={tab} onopen={() => (selectedId = item.id)} />
		{/each}
		{#if tab === 'other'}
			{#if shown.length === 0}
				<p class="text-sm text-stone-500">記録はまだありません</p>
			{/if}
		{:else}
			<a
				href={resolve('/items/new')}
				class="flex min-h-32 flex-col items-center justify-center gap-2 rounded-2xl border-2 border-dashed border-stone-300 p-3 hover:bg-stone-100"
			>
				<div class="flex flex-col items-center gap-1">
					<img width="50" height="50" src={plus} alt="" />
					<p class="max-w-full truncate font-bold">商品登録</p>
				</div>
			</a>
		{/if}
	</div>
	<LinkButton label="トップページに戻る" href="/top" class="mx-auto w-3/5" />
</Main>

{#if selected}
	<ItemModal
		item={selected}
		{date}
		onclose={() => (selectedId = null)}
		onrenamed={(saved) => (renamed[String(saved.id)] = saved.item_name)}
	/>
{/if}
