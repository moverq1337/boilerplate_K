import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { PageResult } from "@/shared/api/types";
import type { CreatePaymentPayload, Payment, PaymentStatus } from "../model/types";

export const paymentApi = {
  list: (params?: { page?: number; page_size?: number; search?: string; deal_id?: string; status?: PaymentStatus }) =>
    httpClient.get<PageResult<Payment>>("/payments", params),
  create: (payload: CreatePaymentPayload) => httpClient.post<Payment>("/payments", payload),
  sync: (id: string, status?: PaymentStatus) =>
    httpClient.post<Payment>(`/payments/${id}/sync`, status ? { status } : {}),
};

export function usePaymentsQuery(params?: Parameters<typeof paymentApi.list>[0]) {
  return useQuery({
    queryKey: ["payments", params],
    queryFn: () => paymentApi.list(params),
  });
}
