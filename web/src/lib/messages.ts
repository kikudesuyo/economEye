import { ApiError } from '$lib/api';

type Messages = Record<string, string>;

const fallback = '予期せぬエラーが発生しました、もう一度お試しください';

const pick = (error: unknown, messages: Messages, defaultMessage: string) => {
	if (!(error instanceof ApiError)) return fallback;
	return messages[error.code] ?? defaultMessage;
};

export const loginErrorMessage = (error: unknown) =>
	pick(
		error,
		{
			invalid_credentials: 'メールアドレスかパスワードが違います',
			invalid_input: '入力内容を確認してください'
		},
		'ログインに失敗しました、もう一度お試しください'
	);

export const signupErrorMessage = (error: unknown) =>
	pick(
		error,
		{
			email_taken: 'このメールアドレスは既に登録されています',
			invalid_input: '入力内容を確認してください'
		},
		'新規登録に失敗しました、もう一度お試しください'
	);

export const registerItemErrorMessage = (error: unknown) =>
	pick(
		error,
		{
			invalid_input: '入力内容を確認してください',
			item_not_found: '入力した条件の商品は見つかりませんでした',
			duplicate_item: '入力した条件の商品は既に登録されています',
			item_limit: '登録できる商品数の上限に達しています、これ以上登録できません',
			upstream_error: '商品情報の取得に失敗しました、時間をおいてもう一度お試しください',
			unauthorized: 'ログインし直してください'
		},
		'登録に失敗しました、もう一度入力してください'
	);

export const renameItemErrorMessage = (error: unknown) =>
	pick(
		error,
		{
			invalid_input: '商品名を入力してください',
			item_not_found: '商品が見つかりませんでした',
			unauthorized: 'ログインし直してください'
		},
		'商品名の変更に失敗しました'
	);
