<script lang="ts">
	import { resolve } from '$app/paths';
	type Props = { label: string; href: '/top' | '/items' | '/items/new'; class?: string };
	let { label, href, class: className = '' }: Props = $props();
</script>

<a
	href={resolve(href)}
	class="block rounded-2xl bg-slate-300 px-4 py-3 text-center font-bold hover:bg-gray-400 {className}"
>
	{label}
</a>
