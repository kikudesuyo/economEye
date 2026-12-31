export type Condition = 'new' | 'used' | 'both';

export type ItemPriceValue = number | null;

export type Price = { date: string; value: ItemPriceValue };

export type Listing = {
	source: string;
	price: number;
	url: string;
	title: string;
	observed_at: string;
};

export type Item = {
	id: number | string;
	jan_code: string;
	item_name: string;
	condition: Condition;
	image_url: string;
	url: string;
	track_yahoo?: boolean;
	purchased?: boolean;
	checked_at?: string;
	target_price?: number;
	prices: Price[];
	listings?: Listing[];
};

export type User = { email: string };
