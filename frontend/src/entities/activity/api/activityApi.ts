import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { PageResult } from "@/shared/api/types";
import type { Activity, ActivityEntityType, ActivityPayload } from "../model/types";

export const activityApi = {
  list: (params?: { page?: number; page_size?: number; entity_type?: ActivityEntityType; entity_id?: string }) =>
    httpClient.get<PageResult<Activity>>("/activities", params),
  create: (payload: ActivityPayload) => httpClient.post<Activity>("/activities", payload),
};

export function useActivitiesQuery(
  params?: { page?: number; page_size?: number; entity_type?: ActivityEntityType; entity_id?: string },
  enabled = true
) {
  return useQuery({
    queryKey: ["activities", params],
    queryFn: () => activityApi.list(params),
    enabled,
  });
}
