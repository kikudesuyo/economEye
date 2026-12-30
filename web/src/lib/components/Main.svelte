<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { children: Snippet; class?: string };
	let { children, class: className = '' }: Props = $props();
</script>

<main class="mx-auto flex w-full max-w-3xl flex-1 flex-col px-4 py-5 {className}">
	{@render children()}
</main>
