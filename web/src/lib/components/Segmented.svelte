<script lang="ts" generics="T extends string">
	type Props = { options: readonly { id: T; label: string }[]; value: T; label: string };
	let { options, value = $bindable(), label }: Props = $props();
</script>

<div class="flex gap-1 rounded-xl bg-zinc-200/60 p-1" role="group" aria-label={label}>
	{#each options as option (option.id)}
		<button
			type="button"
			aria-pressed={value === option.id}
			onclick={() => (value = option.id)}
			class="flex-1 rounded-lg px-3 py-2 text-sm font-bold text-zinc-500 transition aria-pressed:bg-white aria-pressed:text-zinc-900 aria-pressed:shadow-sm"
		>
			{option.label}
		</button>
	{/each}
</div>
