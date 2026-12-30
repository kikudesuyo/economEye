<script lang="ts">
	import { latestBySource, listingDate, newestFirst, sourceLabel } from '$lib/item/listings';
	import { isHttpUrl } from '$lib/validation';
	import type { Listing } from '$lib/types';

	let { listings }: { listings: Listing[] } = $props();

	let source = $state('');
	const sources = $derived(latestBySource(listings).map((l) => l.source));
	const shown = $derived(newestFirst(listings).filter((l) => source === '' || l.source === source));
</script>

<section class="flex flex-col gap-2" aria-label="出品の履歴">
	<h2 class="font-bold">出品の履歴</h2>
	{#if listings.length === 0}
		<p class="text-sm text-stone-500">記録はまだありません</p>
	{:else}
		<div class="flex flex-wrap gap-2 text-sm">
			{#each ['', ...sources] as s (s)}
				<button
					type="button"
					aria-pressed={source === s}
					onclick={() => (source = s)}
					class="rounded-full border border-stone-300 px-3 py-1 aria-pressed:bg-stone-800 aria-pressed:text-white"
				>
					{s === '' ? 'すべて' : sourceLabel(s)}
				</button>
			{/each}
		</div>
		<ul class="flex max-h-72 flex-col divide-y divide-stone-100 overflow-y-auto">
			{#each shown as l (`${l.url} ${l.price} ${l.observed_at}`)}
				<li class="flex items-center gap-3 py-2 text-sm">
					<div class="flex min-w-0 flex-1 flex-col">
						<span class="truncate">{l.title || sourceLabel(l.source)}</span>
						<span class="text-xs text-stone-500">{listingDate(l)} {sourceLabel(l.source)}</span>
					</div>
					<span class="font-bold">{l.price}円</span>
					{#if isHttpUrl(l.url)}
						<!-- eslint-disable svelte/no-navigation-without-resolve -- 外部サイトへのリンク -->
						<a
							href={l.url}
							target="_blank"
							rel="noopener noreferrer"
							class="rounded-full bg-orange-200 px-3 py-1 font-bold hover:bg-orange-300"
						>
							見る
						</a>
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>
