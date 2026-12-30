<script lang="ts">
	import { resolve } from '$app/paths';
	import { afterNavigate, goto, invalidateAll } from '$app/navigation';
	import type { User } from '$lib/types';

	let { user }: { user: User | null } = $props();

	let open = $state(false);
	afterNavigate(() => (open = false));

	const logout = async () => {
		await fetch('/api/auth/logout', { method: 'POST' });
		await invalidateAll();
		await goto(resolve('/'));
	};

	const links = [
		{ href: '/items', label: '中古・他店' },
		{ href: '/items?view=purchased', label: '購入済み' },
		{ href: '/items/new', label: '商品登録' }
	] as const;
</script>

<svelte:window onkeydown={(event) => event.key === 'Escape' && (open = false)} />

<header class="sticky top-0 z-10 border-b border-zinc-200/70 bg-white">
	<div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
		<a href={user ? resolve('/items') : resolve('/')} class="text-lg font-bold tracking-tight">
			economEye👀
		</a>

		{#if user}
			<button
				type="button"
				aria-label="メニュー"
				aria-expanded={open}
				aria-controls="menu"
				onclick={() => (open = !open)}
				class="flex size-10 flex-col items-center justify-center gap-1 rounded-xl hover:bg-zinc-100"
			>
				{#each [0, 1, 2] as line (line)}
					<span class="h-0.5 w-5 rounded bg-zinc-800"></span>
				{/each}
			</button>
		{:else}
			<div class="flex items-center gap-2">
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
			</div>
		{/if}
	</div>
	{#if user && open}
		<div class="fixed inset-0 top-14" role="presentation" onclick={() => (open = false)}></div>
		<nav id="menu" class="absolute inset-x-0 top-14 mx-auto flex max-w-6xl justify-end px-4">
			<div class="flex w-56 flex-col rounded-2xl bg-white p-2 shadow-lg ring-1 ring-zinc-200">
				{#each links as link (link.href)}
					<a
						href={resolve(link.href)}
						class="rounded-xl px-3 py-3 text-sm font-bold hover:bg-zinc-100"
					>
						{link.label}
					</a>
				{/each}
				<button
					type="button"
					onclick={logout}
					class="rounded-xl px-3 py-3 text-left text-sm font-bold text-zinc-500 hover:bg-zinc-100"
				>
					ログアウト
				</button>
			</div>
		</nav>
	{/if}
</header>
