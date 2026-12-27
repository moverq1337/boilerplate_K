import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { PageResult } from "@/shared/api/types";
import type { Company, CompanyPayload } from "../model/types";

export const companyApi = {
  list: (params?: { page?: number; page_size?: number; search?: string; industry?: string }) =>
    httpClient.get<PageResult<Company>>("/companies", params),
  getById: (id: string) => httpClient.get<Company>(`/companies/${id}`),
  create: (payload: CompanyPayload) => httpClient.post<Company>("/companies", payload),
  update: (id: string, payload: CompanyPayload) => httpClient.put<Company>(`/companies/${id}`, payload),
  delete: (id: string) => httpClient.delete(`/companies/${id}`),
};

export function useCompaniesQuery(params?: { page?: number; page_size?: number; search?: string; industry?: string }) {
  return useQuery({
    queryKey: ["companies", params],
    queryFn: () => companyApi.list(params),
  });
}
