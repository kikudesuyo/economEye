import { describe, expect, it } from 'vitest';
import {
	isHttpUrl,
	isValidEmail,
	isValidJanCode,
	isValidName,
	isValidPassword,
	parseTargetPrice
} from '$lib/validation';

describe('isValidJanCode', () => {
	it('数字 13 桁だけ通す', () => {
		expect(isValidJanCode('4909411084806')).toBe(true);
		expect(isValidJanCode('490941108480')).toBe(false);
		expect(isValidJanCode('49094110848061')).toBe(false);
		expect(isValidJanCode('490941108480a')).toBe(false);
		expect(isValidJanCode('')).toBe(false);
	});
});

describe('isValidName', () => {
	it('trim 後に空でなければ通す', () => {
		expect(isValidName('午後の紅茶')).toBe(true);
		expect(isValidName('   ')).toBe(false);
		expect(isValidName('')).toBe(false);
	});
});

describe('isValidEmail', () => {
	it('x@y.z 形式だけ通す', () => {
		expect(isValidEmail('a@b.co')).toBe(true);
		expect(isValidEmail('a@b')).toBe(false);
		expect(isValidEmail('a b@c.d')).toBe(false);
		expect(isValidEmail('')).toBe(false);
	});
});

describe('isValidPassword', () => {
	it('6 文字以上', () => {
		expect(isValidPassword('123456')).toBe(true);
		expect(isValidPassword('12345')).toBe(false);
	});
});

describe('isHttpUrl', () => {
	it('http と https だけ通す', () => {
		expect(isHttpUrl('https://example.com/a?b=1')).toBe(true);
		expect(isHttpUrl('http://example.com')).toBe(true);
	});
	it('空、未定義、別のスキーム、URL でない文字列は通さない', () => {
		for (const value of [
			'',
			null,
			undefined,
			'javascript:alert(1)',
			'data:text/html,x',
			'ftp://a.test',
			'example.com',
			'//a.test'
		]) {
			expect(isHttpUrl(value)).toBe(false);
		}
	});
});

describe('parseTargetPrice', () => {
	it('空は未設定、1円以上の整数だけを受け付ける', () => {
		expect(parseTargetPrice('')).toBeNull();
		expect(parseTargetPrice(' 800 ')).toBe(800);
		for (const bad of ['0', '-1', '1.5', 'abc', '100000001']) {
			expect(parseTargetPrice(bad)).toBeUndefined();
		}
	});
});
