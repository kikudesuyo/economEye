<script lang="ts">
	import { resolve } from '$app/paths';
	import { goto, invalidateAll } from '$app/navigation';
	import { ApiError, apiRequest } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import Input from '$lib/components/Input.svelte';
	import Main from '$lib/components/Main.svelte';
	import { registerItemErrorMessage } from '$lib/messages';
	import { isValidJanCode, isValidName } from '$lib/validation';
	import type { Condition } from '$lib/types';

	let janCode = $state('');
	let itemName = $state('');
	let condition = $state<Condition>('new');
	let error = $state('');
	let busy = $state(false);

	const conditions: { value: Condition; label: string }[] = [
		{ value: 'new', label: '新品' },
		{ value: 'used', label: '中古' },
		{ value: 'both', label: 'どちらも' }
	];

	const submit = async (event: SubmitEvent) => {
		event.preventDefault();
		error = '';
		const jan = janCode.trim();
		if (!isValidJanCode(jan)) {
			error = 'JANコードが不正です、13桁の数字を入力してください';
			return;
		}
		if (!isValidName(itemName)) {
			error = '商品名を入力してください';
			return;
		}
		busy = true;
		try {
			await apiRequest('/api/items', {
				method: 'POST',
				body: { jan_code: jan, item_name: itemName.trim(), condition }
			});
			await invalidateAll();
			await goto(resolve('/items'));
		} catch (e) {
			if (e instanceof ApiError && e.code === 'unauthorized') {
				await goto(resolve('/login'));
				return;
			}
			error = registerItemErrorMessage(e);
		} finally {
			busy = false;
		}
	};
</script>

<svelte:head><title>商品登録 | economEye</title></svelte:head>

<Main class="gap-12">
	<form class="flex flex-col gap-12" onsubmit={submit} novalidate>
		<div class="flex justify-center">
			<div
				class="mt-4 flex w-full flex-col gap-4 rounded-lg border border-gray-300 bg-neutral-100 p-4 shadow-md md:w-4/5"
			>
				<h1 class="text-center text-xl font-bold md:text-3xl">商品登録</h1>
				<div class="flex flex-col gap-4">
					<Input
						type="text"
						label="JANコード"
						placeholder="商品のJANコードを入力してください"
						inputmode="numeric"
						class="mx-auto w-full flex-col md:w-3/5"
						bind:value={janCode}
					/>
					<Input
						type="text"
						label="商品名"
						placeholder="商品名を入力してください"
						class="mx-auto w-full flex-col md:w-3/5"
						bind:value={itemName}
					/>
					<fieldset class="mx-auto flex w-full flex-col gap-2 md:w-3/5">
						<legend class="font-bold">状態</legend>
						<div class="flex flex-wrap gap-4">
							{#each conditions as option (option.value)}
								<label class="flex items-center gap-2">
									<input
										type="radio"
										name="condition"
										value={option.value}
										bind:group={condition}
									/>
									{option.label}
								</label>
							{/each}
						</div>
					</fieldset>
					<div class="mx-auto w-full md:w-3/5">
						<ErrorMessage message={error} />
					</div>
				</div>
			</div>
		</div>
		<div class="flex justify-center">
			<div class="w-full rounded-lg border border-gray-300 bg-neutral-100 p-4 shadow-md md:w-4/5">
				<h2 class="mb-4 text-2xl font-bold">JANコードとは</h2>
				<ul class="flex list-disc flex-col gap-4 pl-4">
					<li class="text-gray-800">商品につけられた13桁の番号のことです</li>
					<li class="text-gray-800">登録したい番号が分からない場合はWebサイトで検索してください</li>
				</ul>
			</div>
		</div>
		<div class="flex justify-center">
			<Button type="submit" label="登録" disabled={busy} class="w-3/5 md:w-2/5" />
		</div>
	</form>
</Main>
