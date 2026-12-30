<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { children: Snippet; class?: string };
	let { children, class: className = '' }: Props = $props();
</script>

<main class="mx-auto flex w-4/5 flex-1 flex-col {className}">
	{@render children()}
</main>
