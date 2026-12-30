import type { ItemPriceValue } from '$lib/types';
import { calcDeviationFromAverage, formatAverage } from '$lib/item/calcValue';

type Props = {
	prices: ItemPriceValue[];
	price: ItemPriceValue;
};

export const displayPriceDiffMessage = ({ prices, price }: Props) => {
	const average = formatAverage(prices);
	const diff = calcDeviationFromAverage(average, price);
	if (diff === null || Number.isNaN(diff)) {
		return 'データがありません';
	} else if (diff > 0) {
		return `普段より${diff}円高い`;
	} else if (diff < 0) {
		return `普段より${Math.abs(diff)}円安い`;
	}
	return '±0円';
};
