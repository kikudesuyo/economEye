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

<div class="flex gap-4 {className}">
	{#if label}
		<label for={inputId} class="font-bold">{label}</label>
	{/if}
	<input
		id={inputId}
		bind:value
		class="w-full flex-auto appearance-none rounded-md border-2 border-stone-300 bg-white p-2 leading-tight text-gray-700 outline-none focus:border-stone-400 focus:shadow-md md:p-4"
		{...rest}
	/>
</div>
