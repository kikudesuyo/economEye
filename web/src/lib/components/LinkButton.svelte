<script lang="ts">
	import { resolve } from '$app/paths';
	type Props = { label: string; href: '/top' | '/items' | '/items/new'; class?: string };
	let { label, href, class: className = '' }: Props = $props();
</script>

<a
	href={resolve(href)}
	class="block rounded-xl bg-zinc-900 px-4 py-3 text-center text-sm font-bold text-white transition hover:bg-zinc-700 {className}"
>
	{label}
</a>
