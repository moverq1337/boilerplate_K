import { useMutation, useQueryClient } from "@tanstack/react-query";
import { taskApi, type TaskPayload, type TaskStatus } from "@/entities/task";

export function useTaskMutations() {
  const qc = useQueryClient();
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["tasks"] });
    qc.invalidateQueries({ queryKey: ["analytics"] });
  };

  return {
    createTask: useMutation({
      mutationFn: (payload: TaskPayload) => taskApi.create(payload),
      onSuccess: invalidate,
    }),
    updateTask: useMutation({
      mutationFn: ({ id, payload }: { id: string; payload: TaskPayload }) => taskApi.update(id, payload),
      onSuccess: invalidate,
    }),
    updateTaskStatus: useMutation({
      mutationFn: ({ id, status }: { id: string; status: TaskStatus }) => taskApi.updateStatus(id, status),
      onSuccess: invalidate,
    }),
    deleteTask: useMutation({
      mutationFn: (id: string) => taskApi.delete(id),
      onSuccess: invalidate,
    }),
  };
}
