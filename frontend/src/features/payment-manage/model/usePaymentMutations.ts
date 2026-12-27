import { useMutation, useQueryClient } from "@tanstack/react-query";
import { paymentApi, type CreatePaymentPayload, type PaymentStatus } from "@/entities/payment";

export function usePaymentMutations() {
  const qc = useQueryClient();
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["payments"] });
    qc.invalidateQueries({ queryKey: ["activities"] });
    qc.invalidateQueries({ queryKey: ["analytics"] });
  };

  return {
    createPayment: useMutation({
      mutationFn: (payload: CreatePaymentPayload) => paymentApi.create(payload),
      onSuccess: invalidate,
    }),
    syncPayment: useMutation({
      mutationFn: ({ id, status }: { id: string; status?: PaymentStatus }) => paymentApi.sync(id, status),
      onSuccess: invalidate,
    }),
  };
}
