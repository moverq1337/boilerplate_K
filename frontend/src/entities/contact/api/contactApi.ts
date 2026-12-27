import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { PageResult } from "@/shared/api/types";
import type { Contact, ContactPayload } from "../model/types";

export const contactApi = {
  list: (params?: { page?: number; page_size?: number; search?: string; company_id?: string }) =>
    httpClient.get<PageResult<Contact>>("/contacts", params),
  getById: (id: string) => httpClient.get<Contact>(`/contacts/${id}`),
  create: (payload: ContactPayload) => httpClient.post<Contact>("/contacts", payload),
  update: (id: string, payload: ContactPayload) => httpClient.put<Contact>(`/contacts/${id}`, payload),
  delete: (id: string) => httpClient.delete(`/contacts/${id}`),
};

export function useContactsQuery(
  params?: { page?: number; page_size?: number; search?: string; company_id?: string },
  enabled = true
) {
  return useQuery({
    queryKey: ["contacts", params],
    queryFn: () => contactApi.list(params),
    enabled,
  });
}
