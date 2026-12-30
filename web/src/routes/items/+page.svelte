<script lang="ts">
	import { resolve } from '$app/paths';
	import ItemCard from '$lib/components/ItemCard.svelte';
	import ItemModal from '$lib/components/ItemModal.svelte';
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
</script>

<svelte:head><title>商品一覧 | economEye</title></svelte:head>

<Main class="my-8 gap-8">
	{#if data.failed}
		<ErrorMessage message="商品の取得に失敗しました、時間をおいてもう一度お試しください" />
	{/if}
	<div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
		{#each items as item (item.id)}
			<ItemCard {item} {date} onopen={() => (selectedId = item.id)} />
		{/each}
		<a
			href={resolve('/items/new')}
			class="flex flex-col items-center justify-center gap-2 rounded-md border-2 border-gray-300 p-3 hover:bg-gray-200"
		>
			<div class="flex flex-col items-center gap-1">
				<img width="50" height="50" src={plus} alt="" />
				<p class="max-w-full truncate font-bold">商品登録</p>
			</div>
		</a>
	</div>
	<LinkButton label="トップページに戻る" href="/top" class="mx-auto w-3/5" />
</Main>

{#if selected}
	<ItemModal
		item={selected}
		{date}
		editable={true}
		onclose={() => (selectedId = null)}
		onrenamed={(saved) => (renamed[String(saved.id)] = saved.item_name)}
	/>
{/if}
