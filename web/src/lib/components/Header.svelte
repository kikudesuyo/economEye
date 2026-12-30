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
	class="sticky top-0 z-10 border-b border-zinc-200/70 bg-white/90 backdrop-blur supports-backdrop-filter:bg-white/75"
>
	<div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
		<a href={user ? resolve('/items') : resolve('/')} class="text-lg font-bold tracking-tight">
			economEye👀
		</a>

		<div class="flex items-center gap-2">
			{#if user}
				<Button
					label="ログアウト"
					variant="secondary"
					onclick={logout}
					class="px-3 py-1.5 text-xs"
				/>
			{:else}
				<a
					href={resolve('/login')}
					class="rounded-xl px-3 py-1.5 text-xs font-bold text-zinc-700 ring-1 ring-zinc-200 hover:bg-zinc-100"
				>
					ログイン
				</a>
				<a
					href={resolve('/signup')}
					class="rounded-xl bg-zinc-900 px-3 py-1.5 text-xs font-bold text-white hover:bg-zinc-700"
				>
					新規登録
				</a>
			{/if}
		</div>
	</div>
</header>
