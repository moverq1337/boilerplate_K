import { useEffect, useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { ActivityEntityType } from "@/entities/activity";
import { ApiError, httpClient } from "@/shared/api/httpClient";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";

interface SendEmailModalProps {
  open: boolean;
  onClose: () => void;
  defaultTo?: string;
  defaultSubject?: string;
  entityType?: ActivityEntityType;
  entityId?: string;
}

export function SendEmailModal({
  open,
  onClose,
  defaultTo,
  defaultSubject,
  entityType,
  entityId,
}: SendEmailModalProps) {
  const qc = useQueryClient();
  const [to, setTo] = useState("");
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      setTo(defaultTo ?? "");
      setSubject(defaultSubject ?? "");
      setBody("");
      setError(null);
    }
  }, [open, defaultTo, defaultSubject]);

  const sendMutation = useMutation({
    mutationFn: () =>
      httpClient.post("/notifications/email", {
        to,
        subject,
        body,
        entity_type: entityType ?? null,
        entity_id: entityId ?? null,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["activities"] });
      qc.invalidateQueries({ queryKey: ["analytics"] });
      onClose();
    },
    onError: (err) => {
      setError(err instanceof ApiError ? err.message : "Не удалось отправить письмо");
    },
  });

  function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    sendMutation.mutate();
  }

  return (
    <Modal open={open} onClose={onClose} title="Отправить письмо (SMTP)">
      <form onSubmit={handleSubmit} className="space-y-4">
        <Input
          label="Кому (Email)"
          type="email"
          value={to}
          onChange={(e) => setTo(e.target.value)}
          placeholder="client@company.com"
          required
        />
        <Input
          label="Тема письма"
          value={subject}
          onChange={(e) => setSubject(e.target.value)}
          placeholder="Коммерческое предложение"
          required
        />
        <Textarea
          label="Текст письма"
          rows={5}
          value={body}
          onChange={(e) => setBody(e.target.value)}
          placeholder="Здравствуйте! Направляем детали по проекту..."
          required
        />

        {error && (
          <div className="rounded-lg bg-rose-50 px-3 py-2 text-xs text-rose-700 border border-rose-200">
            {error}
          </div>
        )}

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Отмена
          </Button>
          <Button type="submit" loading={sendMutation.isPending}>
            Отправить
          </Button>
        </div>
      </form>
    </Modal>
  );
}
