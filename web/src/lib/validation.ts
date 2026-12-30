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
