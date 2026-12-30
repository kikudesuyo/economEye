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
	import { sortPrices } from '$lib/item/priceDataFormatter';
	import { formatDate } from '$lib/timeUtils';
	import type { Price } from '$lib/types';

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

	let { prices }: { prices: Price[] } = $props();
	let canvas: HTMLCanvasElement;

	$effect(() => {
		const sorted = sortPrices(prices);
		const values = sorted.map((price) => price.value);
		const chart = new Chart(canvas, {
			type: 'bar',
			data: {
				labels: sorted.map((price) => formatDate(price.date)),
				datasets: [
					{
						type: 'line',
						label: '平均',
						data: Array(values.length).fill(formatAverage(values)),
						borderColor: 'rgba(119, 119, 119, 1)',
						borderDash: [5, 5],
						tension: 0.1,
						pointRadius: 0
					},
					{
						type: 'bar',
						label: '料金',
						data: values,
						backgroundColor: 'rgba(32, 178, 170, 1)'
					}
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
