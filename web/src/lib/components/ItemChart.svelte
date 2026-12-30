<script lang="ts">
	import {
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
		CategoryScale,
		Legend,
		LinearScale,
		LineController,
		LineElement,
		PointElement,
		Tooltip
	);

	let { prices, listings = [] }: { prices: Price[]; listings?: Listing[] } = $props();
	// 色は販売元に固定する (出品のある販売元が増減しても変わらない)
	const COLORS: Record<string, string> = {
		mercari: '#257de0',
		bookoff: '#f47230',
		rakuten: '#00b894',
		amazon: '#f2a600',
		rakuma: '#ee7fac',
		yahoo_auction: '#008a17',
		yahoo_fleamarket: '#6a4ce2',
		surugaya: '#ec4647'
	};
	const colorOf = (source: string) => COLORS[source] ?? '#71717a';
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
									type: 'line' as const,
									label: 'Yahoo',
									data: dates.map((date) => yahoo.get(date) ?? null),
									borderColor: '#257de0',
									backgroundColor: '#257de0',
									borderWidth: 2,
									pointRadius: values.length > 30 ? 0 : 3,
									pointHitRadius: 12
								}
							]),
					...sources.map((source, i) => ({
						type: 'line' as const,
						label: sourceLabel(source),
						data: dates.map((date) => bySource[i].get(date) ?? null),
						borderColor: colorOf(source),
						backgroundColor: colorOf(source),
						spanGaps: true,
						pointRadius: 3
					}))
				]
			},
			options: {
				plugins: { legend: { position: 'bottom', labels: { boxWidth: 10, boxHeight: 10 } } },
				interaction: { mode: 'index', intersect: false },
				scales: {
					x: { grid: { display: false }, ticks: { maxTicksLimit: 6, maxRotation: 0 } },
					y: { grid: { color: '#f4f4f5' }, border: { display: false } }
				},
				responsive: true
			}
		});
		return () => chart.destroy();
	});
</script>

<div class="flex w-full justify-center">
	<div class="w-full">
		<div role="img" aria-label="価格推移のグラフ">
			<canvas bind:this={canvas}></canvas>
		</div>
	</div>
</div>
