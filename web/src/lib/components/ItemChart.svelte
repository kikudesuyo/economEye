<script lang="ts">
	import {
		BarController,
		BarElement,
		CategoryScale,
		Chart,
		Legend,
		LinearScale,
		LineController,
		LineElement,
		PointElement,
		Tooltip
	} from 'chart.js';
	import { formatAverage } from '$lib/item/calcValue';
	import { lowestByDate, sourceLabel } from '$lib/item/listings';
	import { sortPrices } from '$lib/item/priceDataFormatter';
	import { formatDate } from '$lib/timeUtils';
	import type { Listing, Price } from '$lib/types';

	Chart.register(
		BarController,
		BarElement,
		CategoryScale,
		Legend,
		LinearScale,
		LineController,
		LineElement,
		PointElement,
		Tooltip
	);

	let { prices, listings = [] }: { prices: Price[]; listings?: Listing[] } = $props();
	const COLORS = ['#e11d48', '#7c3aed', '#ea580c', '#2563eb', '#65a30d', '#a16207'];
	let canvas: HTMLCanvasElement;

	$effect(() => {
		const sorted = sortPrices(prices);
		const values = sorted.map((price) => price.value);
		const yahoo = new Map(sorted.map((price) => [price.date, price.value]));
		const sources = [...new Set(listings.map((l) => l.source))].sort();
		const bySource = sources.map((s) => lowestByDate(listings.filter((l) => l.source === s)));
		// YYYY/MM/DD は文字列順が日付順
		const dates = [...new Set([...yahoo.keys(), ...bySource.flatMap((m) => [...m.keys()])])].sort();
		const chart = new Chart(canvas, {
			type: 'bar',
			data: {
				labels: dates.map(formatDate),
				datasets: [
					...(sorted.length === 0
						? []
						: [
								{
									type: 'line' as const,
									label: '平均',
									data: Array(dates.length).fill(formatAverage(values)),
									borderColor: 'rgba(119, 119, 119, 1)',
									borderDash: [5, 5],
									tension: 0.1,
									pointRadius: 0
								},
								{
									type: 'bar' as const,
									label: 'Yahoo!ショッピング',
									data: dates.map((date) => yahoo.get(date) ?? null),
									backgroundColor: 'rgba(32, 178, 170, 1)'
								}
							]),
					...sources.map((source, i) => ({
						type: 'line' as const,
						label: sourceLabel(source),
						data: dates.map((date) => bySource[i].get(date) ?? null),
						borderColor: COLORS[i % COLORS.length],
						backgroundColor: COLORS[i % COLORS.length],
						spanGaps: true,
						pointRadius: 3
					}))
				]
			},
			options: {
				plugins: { legend: { position: 'bottom' } },
				responsive: true
			}
		});
		return () => chart.destroy();
	});
</script>

<div class="flex w-full justify-center">
	<div class="w-full sm:w-2/3">
		<div role="img" aria-label="価格推移のグラフ">
			<canvas bind:this={canvas}></canvas>
		</div>
	</div>
</div>
