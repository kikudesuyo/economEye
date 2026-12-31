import { expect, test, type Page } from '@playwright/test';

const API = 'http://localhost:8080';

// hydration 前に送信すると素のフォーム送信になるので、読み込みが落ち着くまで待つ
const open = async (page: Page, path: string) => {
	await page.goto(path);
	await page.waitForLoadState('networkidle');
};

test.beforeEach(async ({ request }) => {
	await request.post(`${API}/__reset`);
});

const signup = async (page: Page, email = 'taro@example.com') => {
	await open(page, '/signup');
	await page.getByLabel('メールアドレス').fill(email);
	await page.getByLabel('パスワード(6文字以上)').fill('secret123');
	await page.getByLabel('パスワード確認用').fill('secret123');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items$/);
};

const registerItem = async (page: Page, name: string, isbn = '') => {
	await open(page, '/items/new');
	await page.getByLabel('商品名').fill(name);
	await page.getByLabel('ISBN（なくてもよい）').fill(isbn);
	await page.getByRole('button', { name: '登録' }).click();
};

const openMenu = async (page: Page, label: string) => {
	await page.getByRole('button', { name: 'メニュー' }).click();
	const menu = page.locator('#menu');
	await menu.getByText(label, { exact: true }).click();
};

test('未ログインで商品ページと以前のトップは /login へ戻される', async ({ page }) => {
	await open(page, '/');
	await expect(page.getByRole('link', { name: '新規登録' })).toBeVisible();
	for (const path of ['/items', '/items/new', '/top']) {
		await open(page, path);
		await expect(page).toHaveURL(/\/login$/);
	}
});

test('入力検証とログインの失敗が画面に出る', async ({ page }) => {
	await open(page, '/login');
	await page.getByRole('button', { name: 'ログイン' }).click();
	await expect(page.getByRole('alert')).toHaveText('正しいメールアドレスを入力してください');

	await page.getByLabel('メールアドレス').fill('nobody@example.com');
	await page.getByLabel('パスワード').fill('123');
	await page.getByRole('button', { name: 'ログイン' }).click();
	await expect(page.getByRole('alert')).toHaveText('パスワードは6文字以上で入力してください');

	await page.getByLabel('パスワード').fill('wrongpass');
	await page.getByRole('button', { name: 'ログイン' }).click();
	await expect(page.getByRole('alert')).toHaveText('メールアドレスかパスワードが違います');
});

test('登録、詳細、商品名の変更、購入済み、削除、ログアウト', async ({ page }) => {
	await signup(page);
	await expect(page.getByText('商品が登録されていません')).toBeVisible();

	await registerItem(page, 'テスト', '123');
	await expect(page.getByRole('alert')).toContainText('13桁の数字');
	await registerItem(page, 'リーダブルコード');
	await expect(page).toHaveURL(/\/items$/);
	await expect(page.getByTestId('item-card')).toContainText('最安 メルカリ');
	await expect(page.getByTestId('item-card')).toContainText('1,800円');
	await expect(page.getByTestId('item-card')).toContainText('確認');

	await page.getByRole('button', { name: 'リーダブルコードを開く' }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog).toContainText('Duet が出品ページを見て記録した価格');
	await expect(dialog.getByRole('link', { name: '見る' })).toHaveAttribute('target', '_blank');
	await dialog.getByLabel('目標価格（円）').fill('2000');
	await dialog.getByRole('button', { name: '目標を保存' }).click();
	await expect(dialog.getByRole('button', { name: '保存しました' })).toBeVisible();
	await dialog.getByRole('button', { name: '閉じる' }).click();
	await expect(page.getByTestId('item-card')).toContainText('目標 2,000円 以下');
	await page.getByRole('button', { name: 'リーダブルコードを開く' }).click();
	await dialog.getByRole('button', { name: '編集' }).click();
	await dialog.getByLabel('商品名').fill('改訂版');
	await dialog.getByRole('button', { name: '保存', exact: true }).click();
	await expect(dialog.getByTestId('modal-item-name')).toHaveText('改訂版');

	// 購入済みにするとメニューの「購入済み」へ移る
	await dialog.getByRole('button', { name: '購入済みにする' }).click();
	await expect(page.getByTestId('item-card')).toHaveCount(0);
	await openMenu(page, '購入済み');
	await expect(page.getByRole('heading', { name: '購入済み' })).toBeVisible();
	await page.getByRole('button', { name: '改訂版を開く' }).click();
	await page.getByRole('button', { name: '未購入に戻す' }).click();
	await expect(page.getByTestId('item-card')).toHaveCount(0);

	await openMenu(page, '中古・他店');
	await page.getByRole('button', { name: '整理' }).click();
	await page.getByRole('button', { name: '改訂版を選択' }).click();
	await page.getByRole('button', { name: '削除', exact: true }).click();
	await page.getByRole('button', { name: '削除する' }).click();
	await expect(page.getByTestId('item-card')).toHaveCount(0);

	await openMenu(page, 'ログアウト');
	await expect(page).toHaveURL(/\/$/);
});

test('登録済みのメールで新規登録するとエラー、ログインできる', async ({ page, context }) => {
	await signup(page, 'hanako@example.com');
	await context.clearCookies();

	await open(page, '/signup');
	await page.getByLabel('メールアドレス').fill('hanako@example.com');
	await page.getByLabel('パスワード(6文字以上)').fill('secret123');
	await page.getByLabel('パスワード確認用').fill('secret123');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page.getByRole('alert')).toHaveText('このメールアドレスは既に登録されています');

	await open(page, '/login');
	await page.getByLabel('メールアドレス').fill('Hanako@Example.com');
	await page.getByLabel('パスワード').fill('secret123');
	await page.getByRole('button', { name: 'ログイン' }).click();
	await expect(page).toHaveURL(/\/items$/);
	await expect(page.getByRole('button', { name: 'メニュー' })).toBeVisible();
});
