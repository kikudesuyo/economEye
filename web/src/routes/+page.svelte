<script lang="ts">
	import { resolve } from '$app/paths';
	import Main from '$lib/components/Main.svelte';

	const features = [
		{ title: 'Yahoo', description: '登録した商品の価格を毎日記録' },
		{ title: '中古・他店', description: 'メルカリなどで見つけた価格とリンクを保存' }
	];
</script>

<Main class="items-center justify-center gap-8 text-center">
	<div class="flex flex-col gap-2">
		<h1 class="text-4xl font-bold tracking-tight">economEye👀</h1>
		<p class="text-zinc-500">価格の記録</p>
	</div>
	<ul class="grid w-full max-w-sm gap-2 text-left sm:max-w-2xl sm:grid-cols-2">
		{#each features as feature (feature.title)}
			<li class="rounded-2xl bg-white p-4 ring-1 ring-zinc-200">
				<p class="font-bold">{feature.title}</p>
				<p class="text-sm text-zinc-500">{feature.description}</p>
			</li>
		{/each}
	</ul>
	<a href={resolve('/top')} class="text-sm text-zinc-500 underline">サンプルを見る</a>
</Main>
