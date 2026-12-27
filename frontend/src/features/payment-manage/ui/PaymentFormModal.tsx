import { useEffect, useState, type FormEvent } from "react";
import { useDealsQuery } from "@/entities/deal";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";
import { Select } from "@/shared/ui/Select";
import { usePaymentMutations } from "../model/usePaymentMutations";

interface PaymentFormModalProps {
  open: boolean;
  onClose: () => void;
  defaultDealId?: string;
  defaultAmount?: number;
  defaultDescription?: string;
}

export function PaymentFormModal({
  open,
  onClose,
  defaultDealId,
  defaultAmount,
  defaultDescription,
}: PaymentFormModalProps) {
  const { data: dealsPage } = useDealsQuery({ page_size: 100 });
  const { createPayment } = usePaymentMutations();

  const [dealId, setDealId] = useState("");
  const [amount, setAmount] = useState("");
  const [currency, setCurrency] = useState("RUB");
  const [description, setDescription] = useState("");

  useEffect(() => {
    if (open) {
      setDealId(defaultDealId ?? "");
      setAmount(defaultAmount ? String(defaultAmount) : "");
      setCurrency("RUB");
      setDescription(defaultDescription ?? "");
    }
  }, [open, defaultDealId, defaultAmount, defaultDescription]);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    await createPayment.mutateAsync({
      deal_id: dealId || null,
      amount: Number(amount),
      currency,
      description,
    });
    onClose();
  }

  return (
    <Modal open={open} onClose={onClose} title="Выставить счет через ЮKassa">
      <form onSubmit={handleSubmit} className="space-y-4">
        <Select
          label="Сделка"
          value={dealId}
          onChange={(e) => {
            const nextId = e.target.value;
            setDealId(nextId);
            const selected = (dealsPage?.items ?? []).find((d) => d.id === nextId);
            if (selected && !amount) {
              setAmount(String(selected.amount));
            }
          }}
          placeholder="Без привязки к сделке"
          options={(dealsPage?.items ?? []).map((d) => ({ value: d.id, label: d.title }))}
        />

        <div className="grid grid-cols-2 gap-3">
          <Input
            label="Сумма"
            type="number"
            min="1"
            step="0.01"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            required
          />
          <Select
            label="Валюта"
            value={currency}
            onChange={(e) => setCurrency(e.target.value)}
            options={[
              { value: "RUB", label: "RUB" },
              { value: "USD", label: "USD" },
              { value: "EUR", label: "EUR" },
            ]}
          />
        </div>

        <Textarea
          label="Назначение платежа"
          rows={3}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Оплата подписки / этапа внедрения..."
        />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Отмена
          </Button>
          <Button type="submit" loading={createPayment.isPending}>
            Создать ссылку на оплату
          </Button>
        </div>
      </form>
    </Modal>
  );
}
