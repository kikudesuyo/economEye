import { today } from '$lib/timeUtils';
import type { Listing } from '$lib/types';

const LABELS: Record<string, string> = {
	mercari: 'メルカリ',
	rakuma: 'ラクマ',
	yahoo_auction: 'Yahoo!オークション',
	yahoo_fleamarket: 'Yahoo!フリマ',
	amazon: 'Amazon',
	rakuten: '楽天市場',
	bookoff: 'ブックオフ',
	surugaya: '駿河屋',
	other: 'その他'
};

export const sourceLabel = (source: string): string => LABELS[source] ?? source;

/** 出品を確認した日本時間の日 (YYYY/MM/DD) */
export const listingDate = (listing: Listing): string => today(new Date(listing.observed_at));

/** 販売元ごとに、いちばん新しい日の出品の中の最安値を 1 件ずつ返す (価格の安い順) */
export const latestBySource = (listings: Listing[]): Listing[] => {
	const best = new Map<string, Listing>();
	for (const l of listings) {
		const current = best.get(l.source);
		const date = listingDate(l);
		if (
			!current ||
			date > listingDate(current) ||
			(date === listingDate(current) && l.price < current.price)
		) {
			best.set(l.source, l);
		}
	}
	return [...best.values()].sort((a, b) => a.price - b.price);
};

/** 日ごとの最安値 (グラフ用) */
export const lowestByDate = (listings: Listing[]): Map<string, number> => {
	const out = new Map<string, number>();
	for (const l of listings) {
		const date = listingDate(l);
		const current = out.get(date);
		if (current === undefined || l.price < current) out.set(date, l.price);
	}
	return out;
};

export const newestFirst = (listings: Listing[]): Listing[] =>
	[...listings].sort((a, b) => Date.parse(b.observed_at) - Date.parse(a.observed_at));

/** Yahoo の自動取得をする商品 (サンプルは指定が無いので含める) */
export const isYahooItem = (item: { track_yahoo?: boolean }): boolean => item.track_yahoo !== false;

/** 中古・他店のタブに出す商品。中古で探している商品は出品が無くても出す */
export const isOtherItem = (item: {
	track_yahoo?: boolean;
	condition?: string;
	listings?: Listing[];
}): boolean =>
	item.track_yahoo === false ||
	(item.condition !== undefined && item.condition !== 'new') ||
	(item.listings?.length ?? 0) > 0;
