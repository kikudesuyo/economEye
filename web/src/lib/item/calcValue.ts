import type { ItemPriceValue } from '$lib/types';

const calcAverage = (prices: ItemPriceValue[]) => {
	const validPrices = prices.filter((price): price is number => price !== null);
	const sum = validPrices.reduce((acc, cur) => acc + cur, 0);
	return sum / validPrices.length;
};

/** null を除いた平均を四捨五入する。有効な価格がなければ NaN */
export const formatAverage = (prices: ItemPriceValue[]) => Math.round(calcAverage(prices));

export const calcDeviationFromAverage = (average: number, price: ItemPriceValue) => {
	if (price === null) return null;
	return price - average;
};
