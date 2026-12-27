import { useEffect, useState, type FormEvent } from "react";
import { useCompaniesQuery } from "@/entities/company";
import { useContactsQuery } from "@/entities/contact";
import { useDealStagesQuery, type Deal } from "@/entities/deal";
import { useUsersQuery } from "@/entities/user";
import { toDateInputValue, toISOFromDateInput } from "@/shared/lib/format";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";
import { Select } from "@/shared/ui/Select";
import { useDealMutations } from "../model/useDealMutations";

interface DealFormModalProps {
  open: boolean;
  onClose: () => void;
  deal?: Deal | null;
}

export function DealFormModal({ open, onClose, deal }: DealFormModalProps) {
  const { data: stages = [] } = useDealStagesQuery();
  const { data: companiesPage } = useCompaniesQuery({ page_size: 100 });
  const { data: contactsPage } = useContactsQuery({ page_size: 100 });
  const { data: usersPage } = useUsersQuery({ page_size: 100 });
  const { createDeal, updateDeal } = useDealMutations();

  const [title, setTitle] = useState("");
  const [amount, setAmount] = useState("0");
  const [currency, setCurrency] = useState("USD");
  const [stageId, setStageId] = useState("");
  const [companyId, setCompanyId] = useState("");
  const [contactId, setContactId] = useState("");
  const [ownerId, setOwnerId] = useState("");
  const [closeDate, setCloseDate] = useState("");
  const [description, setDescription] = useState("");

  useEffect(() => {
    if (deal) {
      setTitle(deal.title);
      setAmount(String(deal.amount));
      setCurrency(deal.currency || "USD");
      setStageId(deal.stage_id);
      setCompanyId(deal.company_id ?? "");
      setContactId(deal.contact_id ?? "");
      setOwnerId(deal.owner_id ?? "");
      setCloseDate(toDateInputValue(deal.expected_close_date));
      setDescription(deal.description ?? "");
    } else {
      setTitle("");
      setAmount("");
      setCurrency("USD");
      setStageId(stages[0]?.id ?? "");
      setCompanyId("");
      setContactId("");
      setOwnerId("");
      setCloseDate("");
      setDescription("");
    }
  }, [deal, open, stages]);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    const payload = {
      title,
      amount: Number(amount) || 0,
      currency,
      stage_id: stageId || null,
      company_id: companyId || null,
      contact_id: contactId || null,
      owner_id: ownerId || null,
      expected_close_date: toISOFromDateInput(closeDate),
      description,
    };

    if (deal) {
      await updateDeal.mutateAsync({ id: deal.id, payload });
    } else {
      await createDeal.mutateAsync(payload);
    }
    onClose();
  }

  const isPending = createDeal.isPending || updateDeal.isPending;

  return (
    <Modal open={open} onClose={onClose} title={deal ? "Редактировать сделку" : "Новая сделка"}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <Input
          label="Название сделки"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="Годовая подписка Enterprise"
          required
        />

        <div className="grid grid-cols-2 gap-3">
          <Input
            label="Сумма"
            type="number"
            min="0"
            step="100"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            required
          />
          <Select
            label="Валюта"
            value={currency}
            onChange={(e) => setCurrency(e.target.value)}
            options={[
              { value: "USD", label: "USD ($)" },
              { value: "EUR", label: "EUR" },
              { value: "RUB", label: "RUB" },
            ]}
          />
        </div>

        <div className="grid grid-cols-2 gap-3">
          <Select
            label="Этап воронки"
            value={stageId}
            onChange={(e) => setStageId(e.target.value)}
            options={stages.map((s) => ({ value: s.id, label: `${s.name} (${s.probability}%)` }))}
          />
          <Input
            label="План закрытия"
            type="date"
            value={closeDate}
            onChange={(e) => setCloseDate(e.target.value)}
          />
        </div>

        <div className="grid grid-cols-2 gap-3">
          <Select
            label="Компания"
            value={companyId}
            onChange={(e) => setCompanyId(e.target.value)}
            placeholder="Не выбрана"
            options={(companiesPage?.items ?? []).map((c) => ({ value: c.id, label: c.name }))}
          />
          <Select
            label="Контакт"
            value={contactId}
            onChange={(e) => setContactId(e.target.value)}
            placeholder="Не выбран"
            options={(contactsPage?.items ?? []).map((c) => ({
              value: c.id,
              label: `${c.first_name} ${c.last_name}`.trim(),
            }))}
          />
        </div>

        <Select
          label="Ответственный"
          value={ownerId}
          onChange={(e) => setOwnerId(e.target.value)}
          placeholder="Текущий пользователь"
          options={(usersPage?.items ?? []).map((u) => ({ value: u.id, label: u.full_name }))}
        />

        <Textarea
          label="Описание"
          rows={3}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Детали сделки, условия, комментарии..."
        />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Отмена
          </Button>
          <Button type="submit" loading={isPending}>
            {deal ? "Сохранить" : "Создать сделку"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
