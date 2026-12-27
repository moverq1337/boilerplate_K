import { useQuery } from "@tanstack/react-query";
import { httpClient } from "@/shared/api/httpClient";
import type { DashboardAnalytics } from "../model/types";

export const analyticsApi = {
  dashboard: () => httpClient.get<DashboardAnalytics>("/analytics/dashboard"),
};

export function useDashboardAnalyticsQuery() {
  return useQuery({
    queryKey: ["analytics", "dashboard"],
    queryFn: () => analyticsApi.dashboard(),
  });
}
