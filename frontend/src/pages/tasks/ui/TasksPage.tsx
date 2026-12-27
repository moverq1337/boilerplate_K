import { useState } from "react";
import { Bell, CheckCircle2, Circle, Pencil, Plus, Trash2 } from "lucide-react";
import { TaskPriorityBadge, TaskStatusBadge, useTasksQuery, type Task } from "@/entities/task";
import { useAuth } from "@/features/auth";
import { TaskFormModal, useTaskMutations } from "@/features/task-manage";
import { formatDate, formatDateTime, isPastDate } from "@/shared/lib/format";
import { Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { EmptyState } from "@/shared/ui/EmptyState";
import { PageLoader } from "@/shared/ui/Spinner";

type TaskFilterTab = "all" | "mine" | "overdue" | "done";

export function TasksPage() {
  const { user, can } = useAuth();
  const canEdit = can("tasks:write");

  const [tab, setTab] = useState<TaskFilterTab>("all");
  const [modalOpen, setModalOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | null>(null);

  const queryParams = {
    page_size: 100,
    assignee_id: tab === "mine" ? user?.id : undefined,
    overdue: tab === "overdue" ? true : undefined,
    status: tab === "done" ? ("done" as const) : undefined,
  };

  const { data, isLoading } = useTasksQuery(queryParams);
  const { updateTaskStatus, deleteTask } = useTaskMutations();

  const tasks = data?.items ?? [];

  function handleToggleDone(task: Task) {
    if (!canEdit) return;
    const nextStatus = task.status === "done" ? "todo" : "done";
    updateTaskStatus.mutate({ id: task.id, status: nextStatus });
  }

  async function handleDelete(task: Task) {
    if (!window.confirm(`Удалить задачу "${task.title}"?`)) return;
    await deleteTask.mutateAsync(task.id);
  }

  const tabs: { id: TaskFilterTab; label: string }[] = [
    { id: "all", label: "Все задачи" },
    { id: "mine", label: "Мои" },
    { id: "overdue", label: "Просроченные" },
    { id: "done", label: "Выполненные" },
  ];

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Задачи и напоминания</h1>
          <p className="text-sm text-slate-500">
            Контроль сроков и фоновая отправка напоминаний через Kafka
          </p>
        </div>
        {canEdit && (
          <Button
            onClick={() => {
              setEditingTask(null);
              setModalOpen(true);
            }}
          >
            <Plus className="h-4 w-4" />
            Новая задача
          </Button>
        )}
      </div>

      <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1 gap-1">
        {tabs.map((t) => (
          <button
            key={t.id}
            type="button"
            onClick={() => setTab(t.id)}
            className={`rounded-lg px-3 py-1.5 text-xs font-medium cursor-pointer transition ${
              tab === t.id ? "bg-indigo-600 text-white" : "text-slate-600 hover:bg-slate-100"
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {isLoading ? (
        <PageLoader />
      ) : tasks.length === 0 ? (
        <EmptyState title="Задач по выбранному фильтру нет" />
      ) : (
        <div className="space-y-2.5">
          {tasks.map((task) => {
            const done = task.status === "done";
            const overdue = !done && isPastDate(task.due_date);

            return (
              <Card key={task.id} className="p-4 flex items-start justify-between gap-4">
                <div className="flex items-start gap-3 min-w-0">
                  <button
                    type="button"
                    disabled={!canEdit}
                    onClick={() => handleToggleDone(task)}
                    className="mt-0.5 text-slate-400 hover:text-indigo-600 disabled:opacity-50 cursor-pointer"
                  >
                    {done ? (
                      <CheckCircle2 className="h-5 w-5 text-emerald-600" />
                    ) : (
                      <Circle className="h-5 w-5" />
                    )}
                  </button>

                  <div className="min-w-0">
                    <p
                      className={`text-sm font-semibold ${
                        done ? "line-through text-slate-400" : "text-slate-900"
                      }`}
                    >
                      {task.title}
                    </p>
                    {task.description && (
                      <p className="mt-0.5 text-xs text-slate-600">{task.description}</p>
                    )}
                    <div className="mt-2 flex flex-wrap items-center gap-2 text-xs">
                      <TaskStatusBadge status={task.status} />
                      <TaskPriorityBadge priority={task.priority} />
                      <span className="text-slate-500">Исполнитель: {task.assignee_name || "-"}</span>
                      {task.due_date && (
                        <span className={overdue ? "font-semibold text-rose-600" : "text-slate-500"}>
                          {overdue ? "Просрочено: " : "Срок: "}
                          {formatDate(task.due_date)}
                        </span>
                      )}
                      {task.remind_at && (
                        <span className="inline-flex items-center gap-1 text-indigo-600">
                          <Bell className="h-3 w-3" />
                          {formatDateTime(task.remind_at)}
                        </span>
                      )}
                    </div>
                  </div>
                </div>

                {canEdit && (
                  <div className="flex items-center gap-1 shrink-0">
                    <button
                      type="button"
                      onClick={() => {
                        setEditingTask(task);
                        setModalOpen(true);
                      }}
                      className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-indigo-600 cursor-pointer"
                    >
                      <Pencil className="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleDelete(task)}
                      className="rounded-lg p-1.5 text-slate-400 hover:bg-rose-50 hover:text-rose-600 cursor-pointer"
                    >
                      <Trash2 className="h-4 w-4" />
                    </button>
                  </div>
                )}
              </Card>
            );
          })}
        </div>
      )}

      <TaskFormModal open={modalOpen} onClose={() => setModalOpen(false)} task={editingTask} />
    </div>
  );
}
