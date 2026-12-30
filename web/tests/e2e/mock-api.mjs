// e2e 用の API モック (docs/design.md の契約どおり、状態はメモリ上)
// 画面のサーバー側 load も API を呼ぶので、ブラウザの page.route ではなく実際にポートで待ち受ける
import http from 'node:http';

const PORT = Number(process.env.E2E_API_PORT ?? 8080);
const COOKIE = 'economeye_session';

/** @type {Map<string, {password: string, items: object[]}>} */
let users = new Map();
let nextId = 1;

const jstDate = new Intl.DateTimeFormat('en-CA', {
	timeZone: 'Asia/Tokyo',
	year: 'numeric',
	month: '2-digit',
	day: '2-digit'
});
const days = (count) =>
	Array.from({ length: count }, (_, i) =>
		jstDate.format(new Date(Date.now() - (count - 1 - i) * 86400000)).replaceAll('-', '/')
	);

const placeholderImage =
	'data:image/svg+xml,' +
	encodeURIComponent(
		'<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120"><rect width="120" height="120" rx="12" fill="#e2e8f0"/><circle cx="60" cy="60" r="28" fill="#20b2aa"/></svg>'
	);

const makePrices = () => {
	const dates = days(14);
	return dates.map((date, i) => ({
		date,
		// 先頭の 2 日は商品なし、最後の日は平均より安い
		value: i < 2 ? null : i === dates.length - 1 ? 1800 : 2000 + (i % 3) * 50
	}));
};

const send = (res, status, body, headers = {}) => {
	res.writeHead(status, { 'content-type': 'application/json', ...headers });
	res.end(JSON.stringify(body));
};
const fail = (res, status, code) => send(res, status, { meta: {}, error: { code } });

const readBody = (req) =>
	new Promise((resolve) => {
		let raw = '';
		req.on('data', (chunk) => (raw += chunk));
		req.on('end', () => {
			try {
				resolve(raw ? JSON.parse(raw) : {});
			} catch {
				resolve({});
			}
		});
	});

const sessionEmail = (req) => {
	const match = /(?:^|;\s*)economeye_session=([^;]+)/.exec(req.headers.cookie ?? '');
	const email = match ? decodeURIComponent(match[1]) : null;
	return email && users.has(email) ? email : null;
};
const setCookie = (email, maxAge = 2592000) =>
	`${COOKIE}=${email ? encodeURIComponent(email) : ''}; Path=/; HttpOnly; SameSite=Lax; Max-Age=${maxAge}`;

const server = http.createServer(async (req, res) => {
	const url = new URL(req.url, 'http://localhost');
	const key = `${req.method} ${url.pathname}`;

	if (key === 'POST /__reset') {
		users = new Map();
		nextId = 1;
		return send(res, 200, {});
	}
	if (key === 'GET /api/health') return send(res, 200, { meta: {} });

	if (key === 'POST /api/auth/signup' || key === 'POST /api/auth/login') {
		const body = await readBody(req);
		const email = String(body.email ?? '')
			.trim()
			.toLowerCase();
		const password = String(body.password ?? '');
		if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email) || password.length < 6) {
			return fail(res, 400, 'invalid_input');
		}
		if (key.endsWith('signup')) {
			if (users.has(email)) return fail(res, 409, 'email_taken');
			users.set(email, { password, items: [] });
			return send(res, 201, { meta: {}, data: { email } }, { 'set-cookie': setCookie(email) });
		}
		if (users.get(email)?.password !== password) return fail(res, 401, 'invalid_credentials');
		return send(res, 200, { meta: {}, data: { email } }, { 'set-cookie': setCookie(email) });
	}
	if (key === 'POST /api/auth/logout') {
		return send(res, 200, { meta: {} }, { 'set-cookie': setCookie(null, 0) });
	}

	const email = sessionEmail(req);
	if (!email) return fail(res, 401, 'unauthorized');
	const user = users.get(email);

	if (key === 'GET /api/auth/me') return send(res, 200, { meta: {}, data: { email } });
	if (key === 'GET /api/items') return send(res, 200, { meta: {}, data_list: user.items });
	if (key === 'POST /api/items') {
		const body = await readBody(req);
		if (!/^\d{13}$/.test(body.jan_code ?? '') || !String(body.item_name ?? '').trim()) {
			return fail(res, 400, 'invalid_input');
		}
		if (!['new', 'used', 'both'].includes(body.condition)) return fail(res, 400, 'invalid_input');
		if (user.items.some((i) => i.jan_code === body.jan_code && i.condition === body.condition)) {
			return fail(res, 409, 'duplicate_item');
		}
		if (body.jan_code === '0000000000000') return fail(res, 404, 'item_not_found');
		const item = {
			id: nextId++,
			jan_code: body.jan_code,
			item_name: String(body.item_name).trim(),
			condition: body.condition,
			image_url: placeholderImage,
			url: 'https://shopping.yahoo.co.jp/',
			prices: makePrices()
		};
		user.items.push(item);
		return send(res, 201, { meta: {}, data: item });
	}
	const patch = /^\/api\/items\/(\d+)$/.exec(url.pathname);
	if (req.method === 'PATCH' && patch) {
		const body = await readBody(req);
		const item = user.items.find((i) => String(i.id) === patch[1]);
		if (!item) return fail(res, 404, 'item_not_found');
		if (!String(body.item_name ?? '').trim()) return fail(res, 400, 'invalid_input');
		item.item_name = String(body.item_name).trim();
		return send(res, 200, { meta: {}, data: item });
	}
	const purchase = /^\/api\/items\/(\d+)\/purchased$/.exec(url.pathname);
	if (req.method === 'PUT' && purchase) {
		const body = await readBody(req);
		const item = user.items.find((i) => String(i.id) === purchase[1]);
		if (!item) return fail(res, 404, 'item_not_found');
		item.purchased = Boolean(body.purchased);
		return send(res, 200, { meta: {}, data: item });
	}
	if (req.method === 'DELETE' && patch) {
		const index = user.items.findIndex((i) => String(i.id) === patch[1]);
		if (index < 0) return fail(res, 404, 'item_not_found');
		user.items.splice(index, 1);
		return send(res, 200, { meta: {}, data: { id: patch[1] } });
	}
	return fail(res, 404, 'item_not_found');
});

server.listen(PORT, () => console.log(`mock api on ${PORT}`));
