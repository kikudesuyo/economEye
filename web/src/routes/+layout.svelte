<script lang="ts">
	import './layout.css';
	import { afterNavigate } from '$app/navigation';
	import Footer from '$lib/components/Footer.svelte';
	import Header from '$lib/components/Header.svelte';

	let { data, children } = $props();

	afterNavigate(() => window.scrollTo(0, 0));
</script>

<svelte:head>
	<title>economEye</title>
</svelte:head>

<div class="flex min-h-dvh flex-col">
	<Header user={data.user} />
	{@render children()}
	<Footer />
</div>
