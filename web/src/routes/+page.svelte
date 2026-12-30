<script lang="ts">
	import Main from '$lib/components/Main.svelte';
	import arrow from '$lib/assets/arrow.svg';
	import graphLogo from '$lib/assets/graph_creating.svg';

	const steps = [
		{ title: 'アカウント作成', description: '' },
		{ title: '商品登録', description: '欲しい商品のJANコードを入力しましょう' },
		{ title: '商品一覧の確認', description: '登録した商品の価格を確認しましょう' }
	];
</script>

<Main class="items-center gap-8 pt-4">
	<div class="flex flex-col">
		<div class="flex flex-col items-center gap-2">
			<h1 class="text-4xl font-bold sm:text-5xl md:text-6xl">economEye👀</h1>
			<p class="text-lg sm:text-xl md:text-2xl">あなたの生活を豊かに</p>
			<p class="text-lg sm:text-xl md:text-2xl">商品の買い時がわかります</p>
		</div>
		<div class="flex flex-col gap-8">
			<div class="container mx-auto p-4">
				<img class="mx-auto w-4/6 md:w-3/5" src={graphLogo} alt="" />
			</div>
			<div class="flex w-full flex-col flex-nowrap justify-center gap-2 md:flex-row md:gap-8">
				{#each steps as step, index (step.title)}
					{#if index > 0}
						<div class="flex items-center justify-center">
							<img src={arrow} alt="" class="size-12 rotate-90 sm:size-24 md:size-32 md:rotate-0" />
						</div>
					{/if}
					<div class="flex w-full flex-col items-center md:w-1/3">
						<div class="size-full rounded-lg bg-white p-4 shadow-xl">
							<div class="my-4 flex items-center">
								<h2 class="text-2xl font-bold">Step {index + 1}: {step.title}</h2>
							</div>
							<p class="text-sm font-bold text-gray-700">{step.description}</p>
						</div>
					</div>
				{/each}
			</div>
		</div>
	</div>
</Main>
