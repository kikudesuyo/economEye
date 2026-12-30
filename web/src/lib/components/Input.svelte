<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = Omit<HTMLInputAttributes, 'value'> & {
		label?: string;
		value: string;
		class?: string;
	};
	let { label, value = $bindable(), class: className = '', id, ...rest }: Props = $props();
	const fallbackId = $props.id();
	const inputId = $derived(id ?? fallbackId);
</script>

<div class="flex gap-1.5 {className}">
	{#if label}
		<label for={inputId} class="text-sm font-bold text-zinc-600">{label}</label>
	{/if}
	<input
		id={inputId}
		bind:value
		class="w-full flex-auto appearance-none rounded-xl bg-white px-3 py-3 text-base ring-1 ring-zinc-200 outline-none focus:ring-2 focus:ring-zinc-900"
		{...rest}
	/>
</div>
