import { describe, expect, it } from 'vitest';
import { calcDeviationFromAverage, formatAverage } from '$lib/item/calcValue';
import { getPriceArray, getPriceValueOnDate, latestDate } from '$lib/item/priceDataFormatter';
import { displayPriceDiffMessage } from '$lib/item/priceDiffMessage';
import { formatDate, today } from '$lib/timeUtils';
import { afternoonTea } from '$lib/data/sample';

describe('formatAverage', () => {
	it('null を除いて平均を四捨五入する', () => {
		expect(formatAverage([100, null, 201])).toBe(151);
		expect(formatAverage([100, 101])).toBe(101);
	});
	it('有効な価格がなければ NaN', () => {
		expect(formatAverage([null, null])).toBeNaN();
	});
});

describe('calcDeviationFromAverage', () => {
	it('平均との差を返す', () => {
		expect(calcDeviationFromAverage(100, 130)).toBe(30);
		expect(calcDeviationFromAverage(100, 80)).toBe(-20);
	});
	it('価格が null なら null', () => {
		expect(calcDeviationFromAverage(100, null)).toBeNull();
	});
});

describe('displayPriceDiffMessage', () => {
	const prices = [100, 200, 300];
	it('高いとき', () => {
		expect(displayPriceDiffMessage({ prices, price: 250 })).toBe('普段より50円高い');
	});
	it('安いとき', () => {
		expect(displayPriceDiffMessage({ prices, price: 150 })).toBe('普段より50円安い');
	});
	it('同じとき', () => {
		expect(displayPriceDiffMessage({ prices, price: 200 })).toBe('±0円');
	});
	it('価格がないとき', () => {
		expect(displayPriceDiffMessage({ prices, price: null })).toBe('データがありません');
	});
	it('平均を出せないとき', () => {
		expect(displayPriceDiffMessage({ prices: [null], price: 100 })).toBe('データがありません');
	});
});

describe('priceDataFormatter', () => {
	const item = {
		prices: [
			{ date: '2026/12/02', value: 300 },
			{ date: '2026/12/01', value: null },
			{ date: '2026/12/03', value: 100 }
		]
	};
	it('日付の昇順の価格を返し、元の配列は変えない', () => {
		expect(getPriceArray(item)).toEqual([null, 300, 100]);
		expect(item.prices[0].date).toBe('2026/12/02');
	});
	it('指定した日の価格を返す', () => {
		expect(getPriceValueOnDate(item, '2026/12/02')).toBe(300);
		expect(getPriceValueOnDate(item, '2026/12/01')).toBeNull();
		expect(getPriceValueOnDate(item, '2026/12/09')).toBeNull();
	});
	it('最後の日付を返す', () => {
		expect(latestDate(item)).toBe('2026/12/03');
		expect(latestDate({ prices: [] })).toBeNull();
		expect(latestDate(afternoonTea)).toBe('2024/07/08');
	});
});

describe('timeUtils', () => {
	it('日本時間の日付で返す', () => {
		// UTC 15:00 は日本時間で翌日 0:00
		expect(today(new Date('2026-12-30T15:00:00Z'))).toBe('2026/12/31');
		expect(today(new Date('2026-12-30T14:59:59Z'))).toBe('2026/12/30');
	});
	it('MM/DD にする', () => {
		expect(formatDate('2026/12/05')).toBe('12/05');
	});
});
