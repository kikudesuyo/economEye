import { LocalStorageService } from "@/data/localStorage/localStorageService";

const BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/+$/, "");
const TOKEN_KEY = "authToken";

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string
  ) {
    super(code);
    this.name = "ApiError";
  }
}

type AuthListener = () => void;
const listeners = new Set<AuthListener>();

export const getToken = () => localStorage.getItem(TOKEN_KEY);

export const subscribeAuth = (listener: AuthListener) => {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
};

// ログイン状態が変わるたびに、前のユーザーの商品キャッシュを破棄する
const updateToken = (token: string | null) => {
  if (token === null) {
    localStorage.removeItem(TOKEN_KEY);
  } else {
    localStorage.setItem(TOKEN_KEY, token);
  }
  new LocalStorageService().removeFromLocalStorage("authUserItemData");
  listeners.forEach((listener) => listener());
};

export const setToken = (token: string) => updateToken(token);
export const clearToken = () => updateToken(null);

export const apiRequest = async <T>(
  path: string,
  { method = "GET", body }: { method?: string; body?: unknown } = {}
): Promise<T> => {
  const token = getToken();
  const headers: Record<string, string> = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["Authorization"] = `Bearer ${token}`;

  const response = await fetch(`${BASE_URL}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  if (!response.ok) {
    // 送ったトークンが無効な場合はログアウト扱いにする
    if (response.status === 401 && token && token === getToken()) {
      clearToken();
    }
    const data = await response.json().catch(() => null);
    throw new ApiError(response.status, data?.error ?? "unknown");
  }
  return (await response.json()) as T;
};
