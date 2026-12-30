import type { Item } from '$lib/types';

export const afternoonTea: Item = {
	id: 'sample-afternoon-tea',
	jan_code: '4909411084806',
	item_name: '午後の紅茶',
	condition: 'new',
	image_url: 'https://item-shopping.c.yimg.jp/i/g/recuerdo_brl171843017329166',
	url: 'https://store.shopping.yahoo.co.jp/recuerdo/brl171843017329166.html',
	prices: [
		{ date: '2024/06/16', value: 2475 },
		{ date: '2024/06/19', value: 2099 },
		{ date: '2024/06/23', value: 2162 },
		{ date: '2024/06/24', value: 2184 },
		{ date: '2024/06/25', value: 2184 },
		{ date: '2024/06/26', value: 2181 },
		{ date: '2024/06/27', value: 2184 },
		{ date: '2024/06/28', value: 2201 },
		{ date: '2024/06/29', value: 2201 },
		{ date: '2024/06/30', value: 2201 },
		{ date: '2024/07/01', value: 2201 },
		{ date: '2024/07/02', value: 2201 },
		{ date: '2024/07/03', value: 2261 },
		{ date: '2024/07/04', value: 2228 },
		{ date: '2024/07/05', value: 2225 },
		{ date: '2024/07/06', value: 2225 },
		{ date: '2024/07/07', value: 2225 },
		{ date: '2024/07/08', value: 2225 }
	]
};

export const pyuregumi: Item = {
	id: 'sample-pyuregumi',
	jan_code: '4902750706200',
	item_name: 'ピュレグミ',
	condition: 'new',
	image_url: 'https://item-shopping.c.yimg.jp/i/g/abcdrug2021_4902750706200-1',
	url: 'https://store.shopping.yahoo.co.jp/abcdrug2021/4902750706200-1.html',
	prices: [
		{ date: '2024/06/28', value: 599 },
		{ date: '2024/06/29', value: 599 },
		{ date: '2024/06/30', value: 599 },
		{ date: '2024/07/01', value: 599 },
		{ date: '2024/07/02', value: 599 },
		{ date: '2024/07/03', value: 599 },
		{ date: '2024/07/04', value: 599 },
		{ date: '2024/07/05', value: 599 },
		{ date: '2024/07/06', value: 599 },
		{ date: '2024/07/07', value: 599 },
		{ date: '2024/07/08', value: 599 }
	]
};

export const smartPhone: Item = {
	id: 'sample-smart-phone',
	jan_code: '4549995429206',
	item_name: 'スマホ',
	condition: 'new',
	image_url: 'https://item-shopping.c.yimg.jp/i/g/noahshoping_4549995429206-op',
	url: 'https://store.shopping.yahoo.co.jp/noahshoping/4549995429206-op.html',
	prices: [
		{ date: '2024/06/24', value: 160800 },
		{ date: '2024/06/25', value: 160800 },
		{ date: '2024/06/26', value: 160800 },
		{ date: '2024/06/27', value: 160800 },
		{ date: '2024/06/28', value: 164188 },
		{ date: '2024/06/29', value: 164188 },
		{ date: '2024/06/30', value: 164188 },
		{ date: '2024/07/01', value: 164188 },
		{ date: '2024/07/02', value: 170800 },
		{ date: '2024/07/03', value: 170800 },
		{ date: '2024/07/04', value: 170800 },
		{ date: '2024/07/05', value: 167800 },
		{ date: '2024/07/06', value: 167800 },
		{ date: '2024/07/07', value: 167800 },
		{ date: '2024/07/08', value: 167800 }
	]
};

export const sampleItems: Item[] = [pyuregumi, afternoonTea, smartPhone];
