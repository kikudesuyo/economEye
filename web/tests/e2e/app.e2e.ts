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

const registerItem = async (page: Page, jan: string, name: string, condition = '新品') => {
	await open(page, '/items/new');
	await page.getByLabel('JANコード').fill(jan);
	await page.getByLabel('商品名').fill(name);
	await page.getByLabel(condition).check();
	await page.getByRole('button', { name: '登録' }).click();
};

test('ゲストはホームとサンプルのトップを見られ、商品ページは /login へ戻される', async ({
	page
}) => {
	await open(page, '/');
	await expect(page.getByRole('heading', { name: 'economEye👀' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'ログイン' })).toBeVisible();
	await expect(page.getByRole('link', { name: '新規登録' })).toBeVisible();

	await open(page, '/login');
	await page.getByRole('link', { name: 'ゲストとしてログイン' }).click();
	await expect(page).toHaveURL(/\/top$/);
	await expect(page.getByText('おすすめ商品はありません')).toBeVisible();

	await open(page, '/items');
	await expect(page).toHaveURL(/\/login$/);
	await open(page, '/items/new');
	await expect(page).toHaveURL(/\/login$/);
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

test('新規登録、ログイン、商品登録、一覧、モーダル、商品名の変更、ログアウト', async ({ page }) => {
	await signup(page);
	await expect(page.getByRole('button', { name: 'ログアウト' })).toBeVisible();
	await expect(page.getByText('記録はまだありません')).toBeVisible();

	// 登録のエラー
	await open(page, '/items/new');
	await page.getByLabel('JANコード').fill('123');
	await page.getByLabel('商品名').fill('テスト');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page.getByRole('alert')).toContainText('13桁の数字');
	await page.getByLabel('JANコード').fill('0000000000000');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page.getByRole('alert')).toHaveText('入力した条件の商品は見つかりませんでした');

	// 登録して一覧へ
	await registerItem(page, '4909411084806', '午後の紅茶');
	await expect(page).toHaveURL(/\/items\?tab=yahoo$/);
	await expect(page.getByTestId('item-card')).toHaveCount(1);
	await expect(page.getByTestId('item-card')).toContainText('午後の紅茶');
	await expect(page.getByTestId('item-card')).toContainText('1,800円');
	await expect(page.getByTestId('item-card')).toContainText('円安い');

	// 同じ商品と状態は重複
	await registerItem(page, '4909411084806', '午後の紅茶');
	await expect(page.getByRole('alert')).toHaveText('入力した条件の商品は既に登録されています');
	await page.getByLabel('中古').check();
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items\?tab=yahoo$/);
	await expect(page.getByTestId('item-card')).toHaveCount(2);

	// モーダル
	await page.getByRole('button', { name: '午後の紅茶を開く' }).first().click();
	const dialog = page.getByRole('dialog');
	await expect(dialog).toBeVisible();
	await expect(dialog).toContainText('今日は');
	await expect(dialog).toContainText('1,800円');
	await expect(dialog).toContainText('普段は');
	await expect(dialog.locator('canvas')).toBeVisible();
	await expect(dialog.getByRole('link', { name: '購入' })).toHaveAttribute('target', '_blank');

	// 商品名の変更
	await dialog.getByRole('button', { name: '編集' }).click();
	await dialog.getByLabel('商品名').fill('');
	await dialog.getByRole('button', { name: '保存' }).click();
	await expect(dialog.getByRole('alert')).toHaveText('商品名を入力してください');
	await dialog.getByLabel('商品名').fill('アフタヌーンティー');
	await dialog.getByRole('button', { name: '保存' }).click();
	await expect(dialog.getByTestId('modal-item-name')).toHaveText('アフタヌーンティー');

	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
	await expect(page.getByTestId('item-card').first()).toContainText('アフタヌーンティー');

	// 再読み込みしても反映されている
	await page.reload();
	await expect(page.getByTestId('item-card').first()).toContainText('アフタヌーンティー');

	// トップのおすすめ
	await open(page, '/top');
	await expect(page.getByTestId('recommended-item').first()).toContainText('円安い');

	// ログアウト
	await page.getByRole('button', { name: 'ログアウト' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('link', { name: 'ログイン' })).toBeVisible();
	await open(page, '/items?tab=yahoo');
	await expect(page).toHaveURL(/\/login$/);
});

test('商品をまとめて削除できる', async ({ page }) => {
	await open(page, '/signup');
	await page.getByLabel('メールアドレス').fill('delete@example.com');
	await page.getByLabel('パスワード(6文字以上)').fill('secret123');
	await page.getByLabel('パスワード確認用').fill('secret123');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items$/);
	await open(page, '/items/new');
	await page.getByLabel('JANコード').fill('4909411084806');
	await page.getByLabel('商品名').fill('午後の紅茶');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items\?tab=yahoo$/);
	await page.waitForLoadState('networkidle');

	await page.getByRole('button', { name: '整理' }).click();
	await page.getByRole('button', { name: '午後の紅茶を選択' }).click();
	await page.getByRole('button', { name: '削除', exact: true }).click();
	await page.getByRole('button', { name: '削除する' }).click();
	await expect(page.getByTestId('item-card')).toHaveCount(0);
});

test('購入済みにすると一覧から外れ、戻せる', async ({ page }) => {
	await open(page, '/signup');
	await page.getByLabel('メールアドレス').fill('buy@example.com');
	await page.getByLabel('パスワード(6文字以上)').fill('secret123');
	await page.getByLabel('パスワード確認用').fill('secret123');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items$/);
	await expect(page.getByRole('button', { name: '中古・他店' })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	await open(page, '/items/new');
	await page.getByLabel('JANコード').fill('4909411084806');
	await page.getByLabel('商品名').fill('午後の紅茶');
	await page.getByRole('button', { name: '登録' }).click();
	await expect(page).toHaveURL(/\/items\?tab=yahoo$/);
	await page.waitForLoadState('networkidle');

	await page.getByRole('button', { name: '午後の紅茶を開く' }).click();
	await page.getByRole('button', { name: '購入済みにする' }).click();
	await expect(page.getByTestId('item-card')).toHaveCount(0);
	await page.getByRole('button', { name: '購入済み', exact: true }).click();
	await page.getByRole('button', { name: '午後の紅茶を開く' }).click();
	await page.getByRole('button', { name: '未購入に戻す' }).click();
	await expect(page.getByTestId('item-card')).toHaveCount(0);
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
	await expect(page.getByRole('button', { name: 'ログアウト' })).toBeVisible();
});
