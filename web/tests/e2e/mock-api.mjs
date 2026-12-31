// e2e 用の API モック (docs/design.md の契約どおり、状態はメモリ上)
// 画面のサーバー側 load も API を呼ぶので、ブラウザの page.route ではなく実際にポートで待ち受ける
import http from 'node:http';

const PORT = Number(process.env.E2E_API_PORT ?? 8080);
const COOKIE = 'economeye_session';

/** @type {Map<string, {password: string, items: object[]}>} */
let users = new Map();
let nextId = 1;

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
		const jan = String(body.jan_code ?? '');
		const name = String(body.item_name ?? '').trim();
		if ((jan && !/^\d{13}$/.test(jan)) || !name) return fail(res, 400, 'invalid_input');
		if (user.items.some((i) => i.item_name === name)) return fail(res, 409, 'duplicate_item');
		const item = {
			id: nextId++,
			jan_code: jan,
			item_name: name,
			condition: 'used',
			track_yahoo: false,
			image_url: '',
			url: '',
			prices: [],
			listings: [
				{
					source: 'mercari',
					price: 1800,
					url: 'https://jp.mercari.com/item/m1',
					title: '美品',
					observed_at: new Date().toISOString()
				}
			]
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
	const target = /^\/api\/items\/(\d+)\/target-price$/.exec(url.pathname);
	if (req.method === 'PUT' && target) {
		const body = await readBody(req);
		const item = user.items.find((i) => String(i.id) === target[1]);
		if (!item) return fail(res, 404, 'item_not_found');
		if (body.target_price === null) delete item.target_price;
		else item.target_price = body.target_price;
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
