export type TaskStatus = "todo" | "in_progress" | "done";
export type TaskPriority = "low" | "medium" | "high";
export type EntityType = "company" | "contact" | "deal";

export interface Task {
  id: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date?: string | null;
  remind_at?: string | null;
  reminder_sent: boolean;
  entity_type?: EntityType | null;
  entity_id?: string | null;
  assignee_id: string;
  assignee_name?: string;
  created_by_id: string;
  completed_at?: string | null;
  created_at: string;
  updated_at: string;
}

export interface TaskPayload {
  title: string;
  description?: string;
  status?: TaskStatus;
  priority?: TaskPriority;
  due_date?: string | null;
  remind_at?: string | null;
  entity_type?: EntityType | null;
  entity_id?: string | null;
  assignee_id?: string | null;
}
