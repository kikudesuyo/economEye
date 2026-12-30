import { describe, expect, it } from 'vitest';
import { latestBySource, lowestByDate, newestFirst, sourceLabel } from './listings';
import type { Listing } from '$lib/types';

const l = (source: string, price: number, observed_at: string): Listing => ({
	source,
	price,
	observed_at,
	url: 'https://example.test/x',
	title: ''
});

const list = [
	l('mercari', 900, '2026-12-01T10:00:00+09:00'),
	l('mercari', 1500, '2026-12-03T10:00:00+09:00'),
	l('mercari', 1200, '2026-12-03T11:00:00+09:00'),
	l('bookoff', 1100, '2026-12-02T10:00:00+09:00')
];

describe('listings', () => {
	it('販売元ごとに最新の日の最安値を返し、安い順に並べる', () => {
		expect(latestBySource(list).map((x) => [x.source, x.price])).toEqual([
			['bookoff', 1100],
			['mercari', 1200]
		]);
	});
	it('日ごとの最安値', () => {
		expect([...lowestByDate(list)]).toEqual([
			['2026/12/01', 900],
			['2026/12/03', 1200],
			['2026/12/02', 1100]
		]);
	});
	it('新しい順に並べ、元の配列は変えない', () => {
		expect(newestFirst(list)[0].price).toBe(1200);
		expect(list[0].price).toBe(900);
	});
	it('知らない販売元はそのまま出す', () => {
		expect(sourceLabel('mercari')).toBe('メルカリ');
		expect(sourceLabel('foo_shop')).toBe('foo_shop');
	});
});
