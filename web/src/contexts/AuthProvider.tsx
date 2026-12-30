import { ReactNode, useSyncExternalStore } from "react";
import { getToken, subscribeAuth } from "@/api/client";
import { logout } from "@/auth/auth";
import { AuthContext } from "@/contexts/AuthContext";

interface AuthProviderProps {
  children: ReactNode;
}

const getIsAuthenticated = () => getToken() !== null;

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const isAuthenticated = useSyncExternalStore(
    subscribeAuth,
    getIsAuthenticated
  );

  return (
    <AuthContext.Provider
      // トークンは同期的に読めるため、読み込み待ちは発生しない
      value={{ isAuthenticated, logout, loading: false }}
    >
      {children}
    </AuthContext.Provider>
  );
};
