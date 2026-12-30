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
	import loginLogo from '$lib/assets/login.svg';
	import padlock from '$lib/assets/padlock.svg';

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
			await goto(resolve('/top'));
		} catch (e) {
			error = loginErrorMessage(e);
		} finally {
			busy = false;
		}
	};
</script>

<svelte:head><title>ログイン | economEye</title></svelte:head>

<Main class="mt-8 gap-4 md:gap-8">
	<div class="flex flex-row items-center justify-center gap-4">
		<img src={padlock} alt="" class="w-6 md:w-10" />
		<h1 class="text-center text-xl font-bold md:text-3xl">ログイン</h1>
	</div>
	<form class="flex flex-col gap-4 md:gap-8" onsubmit={submit} novalidate>
		<div class="flex flex-col">
			<div class="flex items-center justify-center">
				<img src={loginLogo} alt="" class="w-full max-w-md" />
			</div>
			<div class="flex justify-center">
				<div class="w-full md:w-3/5">
					<div class="rounded-lg border border-gray-300 bg-neutral-50 p-4 shadow-lg">
						<div class="flex flex-col gap-8 text-left">
							<Input
								type="email"
								label="メールアドレス"
								placeholder="例) economEye@gmail.com"
								autocomplete="email"
								class="flex-col"
								bind:value={email}
							/>
							<Input
								type="password"
								label="パスワード"
								placeholder="パスワードを入力してください"
								autocomplete="current-password"
								class="flex-col"
								bind:value={password}
							/>
						</div>
					</div>
				</div>
			</div>
		</div>
		<div class="mx-auto w-full md:w-3/5">
			<ErrorMessage message={error} />
		</div>
		<Button type="submit" label="ログイン" disabled={busy} class="mx-auto w-3/5 text-xl" />
	</form>
	<div class="mx-auto flex w-3/5 flex-col items-center justify-center gap-8">
		<div class="flex w-full items-center">
			<span class="grow border-t-4"></span>
			<span class="relative px-2 text-xl">または</span>
			<span class="grow border-t-4"></span>
		</div>
		<a href={resolve('/top')} class="text-xl text-gray-500 underline">ゲストとしてログイン</a>
	</div>
</Main>
