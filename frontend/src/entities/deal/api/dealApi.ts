import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { PageResult } from "@/shared/api/types";
import type { Deal, DealPayload, DealStatus, PipelineStage } from "../model/types";

export const dealApi = {
  listStages: () => httpClient.get<PipelineStage[]>("/deals/stages"),
  list: (params?: { page?: number; page_size?: number; search?: string; stage_id?: string; status?: DealStatus; company_id?: string }) =>
    httpClient.get<PageResult<Deal>>("/deals", params),
  getById: (id: string) => httpClient.get<Deal>(`/deals/${id}`),
  create: (payload: DealPayload) => httpClient.post<Deal>("/deals", payload),
  update: (id: string, payload: DealPayload) => httpClient.put<Deal>(`/deals/${id}`, payload),
  moveStage: (id: string, payload: { stage_id: string; position?: number }) =>
    httpClient.patch<Deal>(`/deals/${id}/stage`, payload),
  delete: (id: string) => httpClient.delete(`/deals/${id}`),
};

export function useDealStagesQuery() {
  return useQuery({
    queryKey: ["deal-stages"],
    queryFn: () => dealApi.listStages(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useDealsQuery(params?: { page?: number; page_size?: number; search?: string; stage_id?: string; status?: DealStatus; company_id?: string }) {
  return useQuery({
    queryKey: ["deals", params],
    queryFn: () => dealApi.list(params),
  });
}
