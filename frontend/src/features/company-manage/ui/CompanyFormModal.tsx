import { useEffect, useState, type FormEvent } from "react";
import type { Company } from "@/entities/company";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";
import { useCompanyMutations } from "../model/useCompanyMutations";

interface CompanyFormModalProps {
  open: boolean;
  onClose: () => void;
  company?: Company | null;
}

export function CompanyFormModal({ open, onClose, company }: CompanyFormModalProps) {
  const { createCompany, updateCompany } = useCompanyMutations();
  const [name, setName] = useState("");
  const [industry, setIndustry] = useState("");
  const [website, setWebsite] = useState("");
  const [phone, setPhone] = useState("");
  const [address, setAddress] = useState("");
  const [notes, setNotes] = useState("");

  useEffect(() => {
    if (company) {
      setName(company.name);
      setIndustry(company.industry);
      setWebsite(company.website);
      setPhone(company.phone);
      setAddress(company.address);
      setNotes(company.notes);
    } else {
      setName("");
      setIndustry("");
      setWebsite("");
      setPhone("");
      setAddress("");
      setNotes("");
    }
  }, [company, open]);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    const payload = { name, industry, website, phone, address, notes };
    if (company) {
      await updateCompany.mutateAsync({ id: company.id, payload });
    } else {
      await createCompany.mutateAsync(payload);
    }
    onClose();
  }

  return (
    <Modal open={open} onClose={onClose} title={company ? "Редактировать компанию" : "Новая компания"}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <Input label="Название" value={name} onChange={(e) => setName(e.target.value)} required />
        <div className="grid grid-cols-2 gap-3">
          <Input label="Отрасль" value={industry} onChange={(e) => setIndustry(e.target.value)} placeholder="SaaS, FinTech..." />
          <Input label="Телефон" value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="+7 495 000-00-00" />
        </div>
        <Input label="Сайт" value={website} onChange={(e) => setWebsite(e.target.value)} placeholder="https://example.com" />
        <Input label="Адрес" value={address} onChange={(e) => setAddress(e.target.value)} />
        <Textarea label="Заметки" rows={3} value={notes} onChange={(e) => setNotes(e.target.value)} />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Отмена
          </Button>
          <Button type="submit" loading={createCompany.isPending || updateCompany.isPending}>
            {company ? "Сохранить" : "Создать"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
