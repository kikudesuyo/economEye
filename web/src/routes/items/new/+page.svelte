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

	let janCode = $state('');
	let itemName = $state('');
	let error = $state('');
	let busy = $state(false);

	const submit = async (event: SubmitEvent) => {
		event.preventDefault();
		error = '';
		const jan = janCode.trim();
		if (jan !== '' && !isValidJanCode(jan)) {
			error = 'ISBN は13桁の数字で入力してください';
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
				body: { jan_code: jan, item_name: itemName.trim(), condition: 'used' }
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

<Main width="max-w-sm" class="gap-6">
	<h1 class="text-2xl font-bold">商品登録</h1>
	<form class="flex flex-col gap-4" onsubmit={submit} novalidate>
		<Input type="text" label="商品名" class="flex-col" bind:value={itemName} />
		<Input
			type="text"
			label="ISBN（なくてもよい）"
			placeholder="13桁の数字"
			inputmode="numeric"
			class="flex-col"
			bind:value={janCode}
		/>
		<ErrorMessage message={error} />
		<Button type="submit" label="登録" disabled={busy} />
	</form>
</Main>
