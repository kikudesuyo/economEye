<script lang="ts">
	import type { HTMLButtonAttributes } from 'svelte/elements';

	type Props = HTMLButtonAttributes & {
		label: string;
		class?: string;
		variant?: 'primary' | 'secondary';
	};
	let {
		label,
		class: className = '',
		variant = 'primary',
		type = 'button',
		...rest
	}: Props = $props();

	const styles = {
		primary: 'bg-zinc-900 text-white hover:bg-zinc-700',
		secondary: 'bg-white text-zinc-700 ring-1 ring-zinc-200 hover:bg-zinc-100'
	};
</script>

<button
	{type}
	class="rounded-xl px-4 py-3 text-center text-sm font-bold transition disabled:opacity-50 {styles[
		variant
	]} {className}"
	{...rest}
>
	{label}
</button>
