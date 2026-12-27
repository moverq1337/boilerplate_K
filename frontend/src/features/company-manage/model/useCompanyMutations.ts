import { useMutation, useQueryClient } from "@tanstack/react-query";
import { companyApi, type CompanyPayload } from "@/entities/company";

export function useCompanyMutations() {
  const qc = useQueryClient();
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["companies"] });
    qc.invalidateQueries({ queryKey: ["analytics"] });
  };

  return {
    createCompany: useMutation({
      mutationFn: (payload: CompanyPayload) => companyApi.create(payload),
      onSuccess: invalidate,
    }),
    updateCompany: useMutation({
      mutationFn: ({ id, payload }: { id: string; payload: CompanyPayload }) => companyApi.update(id, payload),
      onSuccess: invalidate,
    }),
    deleteCompany: useMutation({
      mutationFn: (id: string) => companyApi.delete(id),
      onSuccess: invalidate,
    }),
  };
}
