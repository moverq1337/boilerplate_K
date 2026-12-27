import { useMutation, useQueryClient } from "@tanstack/react-query";
import { dealApi, type DealPayload } from "@/entities/deal";

export function useDealMutations() {
  const qc = useQueryClient();

  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["deals"] });
    qc.invalidateQueries({ queryKey: ["analytics"] });
    qc.invalidateQueries({ queryKey: ["activities"] });
  };

  const createDeal = useMutation({
    mutationFn: (payload: DealPayload) => dealApi.create(payload),
    onSuccess: invalidate,
  });

  const updateDeal = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: DealPayload }) => dealApi.update(id, payload),
    onSuccess: invalidate,
  });

  const moveStage = useMutation({
    mutationFn: ({ id, stage_id, position = 0 }: { id: string; stage_id: string; position?: number }) =>
      dealApi.moveStage(id, { stage_id, position }),
    onSuccess: invalidate,
  });

  const deleteDeal = useMutation({
    mutationFn: (id: string) => dealApi.delete(id),
    onSuccess: invalidate,
  });

  return { createDeal, updateDeal, moveStage, deleteDeal };
}
