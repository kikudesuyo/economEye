// UI 証跡 (スクリーンショットと操作動画) を撮る。EVIDENCE_DIR があるときだけ動く
import { expect, test, type Page } from '@playwright/test';
import { mkdirSync } from 'node:fs';

const dir = process.env.EVIDENCE_DIR;
const API = 'http://localhost:8080';

const viewports = [
	{ name: 'mobile', width: 375, height: 812 },
	{ name: 'pc', width: 1280, height: 800 }
];

const open = async (page: Page, path: string) => {
	await page.goto(path);
	await page.waitForLoadState('networkidle');
};

const signup = async (page: Page) => {
	await open(page, '/signup');
	await page.getByLabel('メールアドレス').fill('taro@example.com');
	await page.getByLabel('パスワード(6文字以上)').fill('secret123');
	await page.getByLabel('パスワード確認用').fill('secret123');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/top$/);
};

const register = async (page: Page, jan: string, name: string, condition: string) => {
	await open(page, '/items/new');
	await page.getByLabel('JANコード').fill(jan);
	await page.getByLabel('商品名').fill(name);
	await page.getByLabel(condition).check();
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items$/);
};

test.skip(!dir, 'EVIDENCE_DIR がない');
test.beforeEach(async ({ request }) => {
	await request.post(`${API}/__reset`);
});

for (const vp of viewports) {
	test(`スクリーンショット ${vp.name}`, async ({ browser }) => {
		mkdirSync(`${dir}/screenshots`, { recursive: true });
		const context = await browser.newContext({ viewport: { width: vp.width, height: vp.height } });
		const page = await context.newPage();
		const shot = (name: string, fullPage = true) =>
			page.screenshot({ path: `${dir}/screenshots/${name}-${vp.name}.png`, fullPage });

		await open(page, '/');
		await shot('1-home');
		await open(page, '/login');
		await shot('2-login');
		await open(page, '/signup');
		await shot('3-signup');
		// 入力エラーの表示
		await page.getByRole('button', { name: '登録' }).click();
		await shot('3b-signup-error');

		await signup(page);
		await register(page, '4909411084806', '午後の紅茶', '新品');
		await register(page, '4902750706200', 'ピュレグミ', '新品');
		await register(page, '4549995429206', 'スマホ', '中古');

		await open(page, '/top');
		await shot('4-top');
		await open(page, '/items/new');
		await page.getByLabel('JANコード').fill('4909411084806');
		await page.getByLabel('商品名').fill('テスト');
		await shot('5-register');
		await open(page, '/items');
		await shot('6-items');
		await page.getByRole('button', { name: '午後の紅茶を開く' }).click();
		await expect(page.getByRole('dialog').locator('canvas')).toBeVisible();
		await page.waitForTimeout(800);
		await shot('7-modal', false);
		await context.close();
	});
}

test('操作動画', async ({ browser }) => {
	mkdirSync(`${dir}/videos`, { recursive: true });
	const context = await browser.newContext({
		viewport: { width: 1280, height: 800 },
		recordVideo: { dir: `${dir}/videos`, size: { width: 1280, height: 800 } }
	});
	const page = await context.newPage();
	const pause = () => page.waitForTimeout(700);

	await open(page, '/');
	await pause();
	await page.getByRole('link', { name: 'ログイン' }).click();
	await expect(page).toHaveURL(/\/login$/);
	await page.waitForLoadState('networkidle');
	// 先に登録済みのユーザーを用意する
	await page.request.post(`${API}/api/auth/signup`, {
		data: { email: 'taro@example.com', password: 'secret123' }
	});
	await page.getByLabel('メールアドレス').fill('taro@example.com');
	await page.getByLabel('パスワード').fill('secret123');
	await pause();
	await page.getByRole('button', { name: 'ログイン' }).click();
	await expect(page).toHaveURL(/\/top$/);
	await pause();
	await page.getByRole('link', { name: '商品登録ページ' }).click();
	await page.waitForLoadState('networkidle');
	await page.getByLabel('JANコード').fill('4909411084806');
	await page.getByLabel('商品名').fill('午後の紅茶');
	await page.getByLabel('新品').check();
	await pause();
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items$/);
	await pause();
	await page.getByRole('button', { name: '午後の紅茶を開く' }).click();
	await expect(page.getByRole('dialog').locator('canvas')).toBeVisible();
	await page.waitForTimeout(1200);
	await page.getByRole('button', { name: '編集' }).click();
	await page.getByLabel('商品名').fill('午後の紅茶 ミルクティー');
	await page.getByRole('button', { name: '保存' }).click();
	await pause();
	await page.keyboard.press('Escape');
	await pause();
	await context.close();
});
