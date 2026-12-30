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
			await goto(resolve('/items?tab=yahoo'));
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

<Main width="max-w-sm" class="gap-6">
	<h1 class="text-2xl font-bold">商品登録</h1>
	<form class="flex flex-col gap-4" onsubmit={submit} novalidate>
		<Input
			type="text"
			label="JANコード"
			placeholder="13桁の数字（本は ISBN）"
			inputmode="numeric"
			class="flex-col"
			bind:value={janCode}
		/>
		<Input type="text" label="商品名" class="flex-col" bind:value={itemName} />
		<fieldset class="flex flex-col gap-1.5">
			<legend class="mb-1.5 text-sm font-bold text-zinc-600">状態</legend>
			<div class="flex gap-2">
				{#each conditions as option (option.value)}
					<label
						class="relative flex-1 cursor-pointer rounded-xl bg-white py-2.5 text-center text-sm font-bold ring-1 ring-zinc-200 has-checked:bg-zinc-900 has-checked:text-white"
					>
						<input
							type="radio"
							name="condition"
							value={option.value}
							bind:group={condition}
							class="absolute inset-0 cursor-pointer opacity-0"
						/>
						{option.label}
					</label>
				{/each}
			</div>
		</fieldset>
		<ErrorMessage message={error} />
		<Button type="submit" label="登録" disabled={busy} />
	</form>
</Main>
