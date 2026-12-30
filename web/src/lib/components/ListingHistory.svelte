<script lang="ts">
	import { latestBySource, listingDate, newestFirst, sourceLabel } from '$lib/item/listings';
	import { formatYen } from '$lib/format';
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
		<p class="text-sm text-zinc-500">記録はまだありません</p>
	{:else}
		<div class="flex flex-wrap gap-2 text-sm">
			{#each ['', ...sources] as s (s)}
				<button
					type="button"
					aria-pressed={source === s}
					onclick={() => (source = s)}
					class="rounded-full border border-zinc-200 px-3 py-1 aria-pressed:bg-zinc-900 aria-pressed:text-white"
				>
					{s === '' ? 'すべて' : sourceLabel(s)}
				</button>
			{/each}
		</div>
		<ul class="flex flex-col divide-y divide-zinc-100">
			{#each shown as l (`${l.url} ${l.price} ${l.observed_at}`)}
				<li class="flex items-center gap-3 py-2 text-sm">
					<div class="flex min-w-0 flex-1 flex-col">
						<span class="font-bold">{sourceLabel(l.source)}</span>
						{#if l.title && l.title !== sourceLabel(l.source)}
							<span class="truncate text-xs text-zinc-600">{l.title}</span>
						{/if}
						<span class="text-xs text-zinc-400">{listingDate(l)} 確認</span>
					</div>
					<span class="font-bold tabular-nums">{formatYen(l.price)}</span>
					{#if isHttpUrl(l.url)}
						<!-- eslint-disable svelte/no-navigation-without-resolve -- 外部サイトへのリンク -->
						<a
							href={l.url}
							target="_blank"
							rel="noopener noreferrer"
							class="rounded-full bg-zinc-100 px-3 py-1 font-bold hover:bg-zinc-200"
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
