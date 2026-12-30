<script lang="ts">
	import { resolve } from '$app/paths';
	import { goto, invalidateAll } from '$app/navigation';
	import { apiRequest } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import Input from '$lib/components/Input.svelte';
	import Main from '$lib/components/Main.svelte';
	import { loginErrorMessage } from '$lib/messages';
	import { isValidEmail, isValidPassword } from '$lib/validation';

	let email = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	const submit = async (event: SubmitEvent) => {
		event.preventDefault();
		error = '';
		const normalized = email.trim().toLowerCase();
		if (!isValidEmail(normalized)) {
			error = '正しいメールアドレスを入力してください';
			return;
		}
		if (!isValidPassword(password)) {
			error = 'パスワードは6文字以上で入力してください';
			return;
		}
		busy = true;
		try {
			await apiRequest('/api/auth/login', {
				method: 'POST',
				body: { email: normalized, password }
			});
			await invalidateAll();
			await goto(resolve('/items'));
		} catch (e) {
			error = loginErrorMessage(e);
		} finally {
			busy = false;
		}
	};
</script>

<svelte:head><title>ログイン | economEye</title></svelte:head>

<Main width="max-w-sm" class="justify-center gap-6">
	<h1 class="text-2xl font-bold">ログイン</h1>
	<form class="flex flex-col gap-4" onsubmit={submit} novalidate>
		<Input
			type="email"
			label="メールアドレス"
			autocomplete="email"
			class="flex-col"
			bind:value={email}
		/>
		<Input
			type="password"
			label="パスワード"
			autocomplete="current-password"
			class="flex-col"
			bind:value={password}
		/>
		<ErrorMessage message={error} />
		<Button type="submit" label="ログイン" disabled={busy} />
	</form>
	<a href={resolve('/top')} class="text-center text-sm text-zinc-500 underline">
		ゲストとしてログイン
	</a>
</Main>
