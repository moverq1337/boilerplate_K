import type { Activity } from "@/entities/activity";
import type { Task } from "@/entities/task";

export interface StageMetric {
  stage_id: string;
  stage_name: string;
  slug: string;
  color: string;
  position: number;
  deals_count: number;
  total_amount: number;
}

export interface DashboardAnalytics {
  total_deals: number;
  open_deals: number;
  won_deals: number;
  lost_deals: number;
  pipeline_value: number;
  won_revenue: number;
  conversion_rate: number;
  total_companies: number;
  total_contacts: number;
  open_tasks: number;
  overdue_tasks: number;
  funnel: StageMetric[];
  recent_activities: Activity[];
  upcoming_tasks: Task[];
}
