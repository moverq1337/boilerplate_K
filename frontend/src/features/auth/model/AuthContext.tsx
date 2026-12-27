import { useCallback, useEffect, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { hasPermission, userApi, type Permission, type User } from "@/entities/user";
import { setUnauthorizedListener } from "@/shared/api/httpClient";
import { tokenStorage } from "@/shared/api/tokenStorage";
import { AuthContext } from "./authContextStore";

export function AuthProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient();
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const clearSession = useCallback(() => {
    tokenStorage.clear();
    setUser(null);
    qc.clear();
  }, [qc]);

  useEffect(() => {
    setUnauthorizedListener(clearSession);
    return () => setUnauthorizedListener(null);
  }, [clearSession]);

  useEffect(() => {
    const token = tokenStorage.getAccessToken();
    if (!token) {
      setIsLoading(false);
      return;
    }

    userApi
      .me()
      .then((me) => setUser(me))
      .catch(() => clearSession())
      .finally(() => setIsLoading(false));
  }, [clearSession]);

  const login = useCallback(async (email: string, password: string) => {
    const res = await userApi.login({ email, password });
    tokenStorage.setTokens(res.tokens);
    setUser(res.user);
  }, []);

  const register = useCallback(async (fullName: string, email: string, password: string) => {
    const res = await userApi.register({ full_name: fullName, email, password });
    tokenStorage.setTokens(res.tokens);
    setUser(res.user);
  }, []);

  const logout = useCallback(async () => {
    try {
      await userApi.logout(tokenStorage.getRefreshToken());
    } catch {
      // Ignore network errors on logout
    }
    clearSession();
  }, [clearSession]);

  const can = useCallback((permission: Permission) => hasPermission(user?.role, permission), [user]);

  return (
    <AuthContext.Provider
      value={{
        user,
        isLoading,
        isAuthenticated: Boolean(user),
        login,
        register,
        logout,
        can,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}
