import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { AuthTokens, PageResult } from "@/shared/api/types";
import type { Role, User } from "../model/types";

export interface AuthResponse {
  user: User;
  tokens: AuthTokens;
}

export const userApi = {
  login: (payload: { email: string; password: string }) =>
    httpClient.post<AuthResponse>("/auth/login", payload, true),
  register: (payload: { email: string; password: string; full_name: string }) =>
    httpClient.post<AuthResponse>("/auth/register", payload, true),
  logout: (refreshToken: string | null) =>
    httpClient.post<void>("/auth/logout", { refresh_token: refreshToken ?? "" }),
  me: () => httpClient.get<User>("/auth/me"),
  list: (params?: { page?: number; page_size?: number; search?: string }) =>
    httpClient.get<PageResult<User>>("/users", params),
  update: (id: string, payload: { role?: Role; is_active?: boolean; full_name?: string }) =>
    httpClient.patch<User>(`/users/${id}`, payload),
};

export function useUsersQuery(params?: { page?: number; page_size?: number; search?: string }) {
  return useQuery({
    queryKey: ["users", params],
    queryFn: () => userApi.list(params),
  });
}

export function useUpdateUserMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: { role?: Role; is_active?: boolean; full_name?: string } }) =>
      userApi.update(id, payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["users"] });
    },
  });
}
