import { createContext } from "react";

interface AuthContextProps {
  isAuthenticated: boolean;
  logout: () => Promise<void>;
  loading: boolean;
}

export const AuthContext = createContext<AuthContextProps | undefined>(
  undefined
);
