export type Condition = 'new' | 'used' | 'both';

export type ItemPriceValue = number | null;

export type Price = { date: string; value: ItemPriceValue };

export type Item = {
	id: number | string;
	jan_code: string;
	item_name: string;
	condition: Condition;
	image_url: string;
	url: string;
	prices: Price[];
};

export type User = { email: string };
