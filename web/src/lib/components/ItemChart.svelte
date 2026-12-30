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
	import { lowestByDate, sourceLabel } from '$lib/item/listings';
	import { formatDate } from '$lib/timeUtils';
	import type { Listing } from '$lib/types';

	Chart.register(
		CategoryScale,
		Legend,
		LinearScale,
		LineController,
		LineElement,
		PointElement,
		Tooltip
	);

	let { listings }: { listings: Listing[] } = $props();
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
		const sources = [...new Set(listings.map((l) => l.source))].sort();
		const bySource = sources.map((s) => lowestByDate(listings.filter((l) => l.source === s)));
		// YYYY/MM/DD は文字列順が日付順
		const dates = [...new Set(bySource.flatMap((m) => [...m.keys()]))].sort();
		const chart = new Chart(canvas, {
			type: 'line',
			data: {
				labels: dates.map(formatDate),
				datasets: sources.map((source, i) => ({
					label: sourceLabel(source),
					data: dates.map((date) => bySource[i].get(date) ?? null),
					borderColor: colorOf(source),
					backgroundColor: colorOf(source),
					spanGaps: true,
					pointRadius: 3
				}))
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

<div role="img" aria-label="価格推移のグラフ" class="w-full">
	<canvas bind:this={canvas}></canvas>
</div>
