import { useMutation, useQueryClient } from "@tanstack/react-query";
import { contactApi, type ContactPayload } from "@/entities/contact";

export function useContactMutations() {
  const qc = useQueryClient();
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["contacts"] });
    qc.invalidateQueries({ queryKey: ["companies"] });
    qc.invalidateQueries({ queryKey: ["analytics"] });
  };

  return {
    createContact: useMutation({
      mutationFn: (payload: ContactPayload) => contactApi.create(payload),
      onSuccess: invalidate,
    }),
    updateContact: useMutation({
      mutationFn: ({ id, payload }: { id: string; payload: ContactPayload }) => contactApi.update(id, payload),
      onSuccess: invalidate,
    }),
    deleteContact: useMutation({
      mutationFn: (id: string) => contactApi.delete(id),
      onSuccess: invalidate,
    }),
  };
}
