<script lang="ts">
	import type { HTMLButtonAttributes } from 'svelte/elements';

	type Props = HTMLButtonAttributes & { label: string; class?: string };
	let { label, class: className = '', type = 'button', ...rest }: Props = $props();
</script>

<button
	{type}
	class="rounded-2xl bg-slate-300 px-4 py-3 text-center font-bold hover:bg-gray-400 disabled:opacity-50 {className}"
	{...rest}
>
	{label}
</button>
