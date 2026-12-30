<script lang="ts">
	import { resolve } from '$app/paths';
	import { goto, invalidateAll } from '$app/navigation';
	import Button from '$lib/components/Button.svelte';
	import type { User } from '$lib/types';

	let { user }: { user: User | null } = $props();

	const logout = async () => {
		await fetch('/api/auth/logout', { method: 'POST' });
		await invalidateAll();
		await goto(resolve('/'));
	};
</script>

<header
	class="sticky top-0 z-10 flex h-16 items-center justify-between border-b-2 border-slate-300 bg-white p-3 shadow-md"
>
	<a
		href={user ? resolve('/top') : resolve('/')}
		class="flex flex-col justify-center text-xl font-bold"
	>
		economEye👀
	</a>

	<div class="flex items-center gap-2">
		{#if user}
			<Button
				label="ログアウト"
				onclick={logout}
				class="px-3 py-1 text-sm sm:px-4 sm:py-3 sm:text-base"
			/>
		{:else}
			<a
				href={resolve('/login')}
				class="flex items-center rounded-2xl bg-slate-300 px-3 py-2 text-sm font-bold hover:bg-gray-400 sm:px-4 sm:text-base"
			>
				ログイン
			</a>
			<a
				href={resolve('/signup')}
				class="flex items-center rounded-2xl bg-slate-300 px-3 py-2 text-sm font-bold hover:bg-gray-400 sm:px-4 sm:text-base"
			>
				新規登録
			</a>
		{/if}
	</div>
</header>
