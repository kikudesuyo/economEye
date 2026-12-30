import type { Item, ItemPriceValue, Price } from '$lib/types';

type WithPrices = Pick<Item, 'prices'>;

export const getPriceValueOnDate = (item: WithPrices, targetDate: string): ItemPriceValue => {
	const price = item.prices.find((price) => price.date === targetDate);
	return price ? price.value : null;
};

/** 日付の昇順に並べた価格 (元の配列は変更しない) */
export const sortPrices = (prices: Price[]): Price[] =>
	[...prices].sort((a, b) => new Date(a.date).getTime() - new Date(b.date).getTime());

export const getPriceArray = (item: WithPrices): ItemPriceValue[] =>
	sortPrices(item.prices).map((entry) => entry.value);

/** 最後の日付 (ゲスト用のサンプルを「今日」として扱うために使う) */
export const latestDate = (item: WithPrices): string | null => {
	const sorted = sortPrices(item.prices);
	return sorted.length > 0 ? sorted[sorted.length - 1].date : null;
};
