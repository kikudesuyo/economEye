import { describe, expect, it } from 'vitest';
import { ApiError } from '$lib/api';
import { loginErrorMessage, registerItemErrorMessage } from '$lib/messages';

describe('エラー文言', () => {
	it('error.code ごとに文言を返す', () => {
		expect(registerItemErrorMessage(new ApiError(409, 'duplicate_item'))).toContain('既に登録');
		expect(registerItemErrorMessage(new ApiError(429, 'item_limit'))).toContain('上限');
		expect(registerItemErrorMessage(new ApiError(404, 'item_not_found'))).toContain(
			'見つかりません'
		);
		expect(loginErrorMessage(new ApiError(401, 'invalid_credentials'))).toContain('違います');
	});
	it('知らないコードと ApiError 以外は既定の文言', () => {
		expect(loginErrorMessage(new ApiError(500, 'internal_error'))).toContain('失敗');
		expect(loginErrorMessage(new Error('x'))).toContain('予期せぬ');
	});
	it('文言に「。」を使わない', () => {
		for (const code of [
			'invalid_input',
			'item_not_found',
			'duplicate_item',
			'item_limit',
			'upstream_error',
			'x'
		]) {
			expect(registerItemErrorMessage(new ApiError(400, code))).not.toContain('。');
		}
	});
});
