import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { PageResult } from "@/shared/api/types";
import type { EntityType, Task, TaskPayload, TaskPriority, TaskStatus } from "../model/types";

export const taskApi = {
  list: (params?: {
    page?: number;
    page_size?: number;
    search?: string;
    status?: TaskStatus;
    priority?: TaskPriority;
    assignee_id?: string;
    entity_type?: EntityType;
    entity_id?: string;
    overdue?: boolean;
  }) => httpClient.get<PageResult<Task>>("/tasks", params),
  create: (payload: TaskPayload) => httpClient.post<Task>("/tasks", payload),
  update: (id: string, payload: TaskPayload) => httpClient.put<Task>(`/tasks/${id}`, payload),
  updateStatus: (id: string, status: TaskStatus) =>
    httpClient.patch<Task>(`/tasks/${id}/status`, { status }),
  delete: (id: string) => httpClient.delete(`/tasks/${id}`),
};

export function useTasksQuery(params?: Parameters<typeof taskApi.list>[0]) {
  return useQuery({
    queryKey: ["tasks", params],
    queryFn: () => taskApi.list(params),
  });
}
