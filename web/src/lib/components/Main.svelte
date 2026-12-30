<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { children: Snippet; class?: string; width?: string };
	let { children, class: className = '', width = 'max-w-6xl' }: Props = $props();
</script>

<main class="mx-auto flex w-full {width} flex-1 flex-col px-4 py-5 {className}">
	{@render children()}
</main>
