import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { activityApi, type ActivityEntityType, type ActivityPayload } from "@/entities/activity";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Select } from "@/shared/ui/Select";

interface AddActivityFormProps {
  entityType: ActivityEntityType;
  entityId: string;
}

export function AddActivityForm({ entityType, entityId }: AddActivityFormProps) {
  const qc = useQueryClient();
  const [type, setType] = useState<ActivityPayload["type"]>("note");
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");

  const createMutation = useMutation({
    mutationFn: (payload: ActivityPayload) => activityApi.create(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["activities"] });
      qc.invalidateQueries({ queryKey: ["analytics"] });
      setTitle("");
      setBody("");
    },
  });

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!body.trim() && !title.trim()) return;
    await createMutation.mutateAsync({
      type,
      entity_type: entityType,
      entity_id: entityId,
      title,
      body,
    });
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-3.5">
      <div className="grid grid-cols-3 gap-2">
        <Select
          value={type}
          onChange={(e) => setType(e.target.value as ActivityPayload["type"])}
          options={[
            { value: "note", label: "Заметка" },
            { value: "call", label: "Звонок" },
            { value: "email", label: "Письмо" },
            { value: "meeting", label: "Встреча" },
          ]}
        />
        <div className="col-span-2">
          <Input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Краткая тема (необязательно)"
          />
        </div>
      </div>
      <Textarea
        rows={2}
        value={body}
        onChange={(e) => setBody(e.target.value)}
        placeholder="Добавить запись в историю активности..."
      />
      <div className="flex justify-end">
        <Button type="submit" size="sm" loading={createMutation.isPending}>
          Добавить запись
        </Button>
      </div>
    </form>
  );
}
