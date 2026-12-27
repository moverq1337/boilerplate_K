import { Badge } from "@/shared/ui/Badge";
import type { TaskPriority, TaskStatus } from "../model/types";

const statusMap: Record<TaskStatus, { label: string; tone: "slate" | "sky" | "emerald" }> = {
  todo: { label: "К выполнению", tone: "slate" },
  in_progress: { label: "В работе", tone: "sky" },
  done: { label: "Выполнено", tone: "emerald" },
};

const priorityMap: Record<TaskPriority, { label: string; tone: "slate" | "amber" | "rose" }> = {
  low: { label: "Низкий", tone: "slate" },
  medium: { label: "Средний", tone: "amber" },
  high: { label: "Высокий", tone: "rose" },
};

export function TaskStatusBadge({ status }: { status: TaskStatus }) {
  const meta = statusMap[status] ?? statusMap.todo;
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}

export function TaskPriorityBadge({ priority }: { priority: TaskPriority }) {
  const meta = priorityMap[priority] ?? priorityMap.medium;
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}
