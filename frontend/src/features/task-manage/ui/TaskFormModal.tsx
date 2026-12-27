import { useEffect, useState, type FormEvent } from "react";
import type { Task, TaskPriority, TaskStatus } from "@/entities/task";
import { useUsersQuery } from "@/entities/user";
import { toDateInputValue, toISOFromDateInput } from "@/shared/lib/format";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";
import { Select } from "@/shared/ui/Select";
import { useTaskMutations } from "../model/useTaskMutations";

interface TaskFormModalProps {
  open: boolean;
  onClose: () => void;
  task?: Task | null;
}

export function TaskFormModal({ open, onClose, task }: TaskFormModalProps) {
  const { data: usersPage } = useUsersQuery({ page_size: 100 });
  const { createTask, updateTask } = useTaskMutations();

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [status, setStatus] = useState<TaskStatus>("todo");
  const [priority, setPriority] = useState<TaskPriority>("medium");
  const [dueDate, setDueDate] = useState("");
  const [remindAt, setRemindAt] = useState("");
  const [assigneeId, setAssigneeId] = useState("");

  useEffect(() => {
    if (task) {
      setTitle(task.title);
      setDescription(task.description);
      setStatus(task.status);
      setPriority(task.priority);
      setDueDate(toDateInputValue(task.due_date));
      setRemindAt(task.remind_at ? task.remind_at.slice(0, 16) : "");
      setAssigneeId(task.assignee_id);
    } else {
      setTitle("");
      setDescription("");
      setStatus("todo");
      setPriority("medium");
      setDueDate("");
      setRemindAt("");
      setAssigneeId("");
    }
  }, [task, open]);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    const payload = {
      title,
      description,
      status,
      priority,
      due_date: toISOFromDateInput(dueDate),
      remind_at: remindAt ? new Date(remindAt).toISOString() : null,
      assignee_id: assigneeId || null,
    };
    if (task) {
      await updateTask.mutateAsync({ id: task.id, payload });
    } else {
      await createTask.mutateAsync(payload);
    }
    onClose();
  }

  return (
    <Modal open={open} onClose={onClose} title={task ? "Редактировать задачу" : "Новая задача"}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <Input label="Задача" value={title} onChange={(e) => setTitle(e.target.value)} required />
        <div className="grid grid-cols-2 gap-3">
          <Select
            label="Статус"
            value={status}
            onChange={(e) => setStatus(e.target.value as TaskStatus)}
            options={[
              { value: "todo", label: "К выполнению" },
              { value: "in_progress", label: "В работе" },
              { value: "done", label: "Выполнено" },
            ]}
          />
          <Select
            label="Приоритет"
            value={priority}
            onChange={(e) => setPriority(e.target.value as TaskPriority)}
            options={[
              { value: "low", label: "Низкий" },
              { value: "medium", label: "Средний" },
              { value: "high", label: "Высокий" },
            ]}
          />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Input label="Срок" type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} />
          <Input
            label="Напоминание (Kafka)"
            type="datetime-local"
            value={remindAt}
            onChange={(e) => setRemindAt(e.target.value)}
          />
        </div>
        <Select
          label="Исполнитель"
          value={assigneeId}
          onChange={(e) => setAssigneeId(e.target.value)}
          placeholder="Текущий пользователь"
          options={(usersPage?.items ?? []).map((u) => ({ value: u.id, label: u.full_name }))}
        />
        <Textarea label="Описание" rows={3} value={description} onChange={(e) => setDescription(e.target.value)} />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Отмена
          </Button>
          <Button type="submit" loading={createTask.isPending || updateTask.isPending}>
            {task ? "Сохранить" : "Создать"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
