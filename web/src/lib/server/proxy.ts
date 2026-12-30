const DROP_REQUEST_HEADERS = ['host', 'connection', 'content-length', 'x-forwarded-proto'];
const DROP_RESPONSE_HEADERS = [
	'content-encoding',
	'content-length',
	'transfer-encoding',
	'connection'
];

/** /api/* を API の origin へ中継する。Cookie と Set-Cookie はそのまま通す */
export async function proxyToApi(
	request: Request,
	url: URL,
	apiOrigin: string,
	forwardFetch: typeof fetch = fetch
): Promise<Response> {
	const headers = new Headers(request.headers);
	for (const name of DROP_REQUEST_HEADERS) headers.delete(name);
	headers.set('x-forwarded-proto', url.protocol.replace(':', ''));

	const hasBody = request.method !== 'GET' && request.method !== 'HEAD';
	const upstream = await forwardFetch(new URL(url.pathname + url.search, apiOrigin), {
		method: request.method,
		headers,
		body: hasBody ? request.body : undefined,
		redirect: 'manual',
		// @ts-expect-error Node の fetch で本文のストリームを渡すときに必要
		duplex: 'half'
	});

	const responseHeaders = new Headers(upstream.headers);
	for (const name of DROP_RESPONSE_HEADERS) responseHeaders.delete(name);
	return new Response(upstream.body, {
		status: upstream.status,
		statusText: upstream.statusText,
		headers: responseHeaders
	});
}
