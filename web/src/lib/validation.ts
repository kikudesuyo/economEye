export const isValidEmail = (email: string) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);

export const isValidPassword = (password: string) => password.length >= 6;

export const isValidJanCode = (input: string) => /^\d{13}$/.test(input);

export const isValidName = (input: string) => input.trim().length > 0;

export const isHttpUrl = (input: string | null | undefined) => {
	if (!input) return false;
	try {
		const { protocol } = new URL(input);
		return protocol === 'http:' || protocol === 'https:';
	} catch {
		return false;
	}
};

export const MAX_TARGET_PRICE = 100_000_000;

/** 目標価格の入力欄の値を解釈する。空は未設定 (null)、不正は undefined */
export const parseTargetPrice = (input: string): number | null | undefined => {
	const text = input.trim();
	if (text === '') return null;
	if (!/^\d+$/.test(text)) return undefined;
	const value = Number(text);
	return value >= 1 && value <= MAX_TARGET_PRICE ? value : undefined;
};
