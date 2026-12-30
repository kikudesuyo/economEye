import { apiRequest, setToken, clearToken } from "@/api/client";

const authenticate = async (path: string, email: string, password: string) => {
  const { token } = await apiRequest<{ token: string }>(path, {
    method: "POST",
    body: { email, password },
  });
  setToken(token);
};

export const signup = (email: string, password: string) =>
  authenticate("/auth/signup", email, password);

export const login = (email: string, password: string) =>
  authenticate("/auth/login", email, password);

export const logout = async () => {
  clearToken();
};

export const isValidEmail = (email: string) => {
  const pattern = /^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,4}$/;
  return pattern.test(email);
};

export const isValidPassword = (password: string) => {
  return password.length >= 6;
};
