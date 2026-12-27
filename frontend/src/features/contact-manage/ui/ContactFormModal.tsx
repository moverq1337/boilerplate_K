import { useEffect, useState, type FormEvent } from "react";
import { useCompaniesQuery } from "@/entities/company";
import type { Contact } from "@/entities/contact";
import { Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";
import { Select } from "@/shared/ui/Select";
import { useContactMutations } from "../model/useContactMutations";

interface ContactFormModalProps {
  open: boolean;
  onClose: () => void;
  contact?: Contact | null;
  defaultCompanyId?: string;
}

export function ContactFormModal({ open, onClose, contact, defaultCompanyId }: ContactFormModalProps) {
  const { data: companiesPage } = useCompaniesQuery({ page_size: 100 });
  const { createContact, updateContact } = useContactMutations();

  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [position, setPosition] = useState("");
  const [companyId, setCompanyId] = useState("");
  const [notes, setNotes] = useState("");

  useEffect(() => {
    if (contact) {
      setFirstName(contact.first_name);
      setLastName(contact.last_name);
      setEmail(contact.email);
      setPhone(contact.phone);
      setPosition(contact.position);
      setCompanyId(contact.company_id ?? "");
      setNotes(contact.notes);
    } else {
      setFirstName("");
      setLastName("");
      setEmail("");
      setPhone("");
      setPosition("");
      setCompanyId(defaultCompanyId ?? "");
      setNotes("");
    }
  }, [contact, defaultCompanyId, open]);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    const payload = {
      first_name: firstName,
      last_name: lastName,
      email,
      phone,
      position,
      company_id: companyId || null,
      notes,
    };
    if (contact) {
      await updateContact.mutateAsync({ id: contact.id, payload });
    } else {
      await createContact.mutateAsync(payload);
    }
    onClose();
  }

  return (
    <Modal open={open} onClose={onClose} title={contact ? "Редактировать контакт" : "Новый контакт"}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="grid grid-cols-2 gap-3">
          <Input label="Имя" value={firstName} onChange={(e) => setFirstName(e.target.value)} required />
          <Input label="Фамилия" value={lastName} onChange={(e) => setLastName(e.target.value)} />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Input label="Email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          <Input label="Телефон" value={phone} onChange={(e) => setPhone(e.target.value)} />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Input label="Должность" value={position} onChange={(e) => setPosition(e.target.value)} />
          <Select
            label="Компания"
            value={companyId}
            onChange={(e) => setCompanyId(e.target.value)}
            placeholder="Без компании"
            options={(companiesPage?.items ?? []).map((c) => ({ value: c.id, label: c.name }))}
          />
        </div>
        <Textarea label="Заметки" rows={3} value={notes} onChange={(e) => setNotes(e.target.value)} />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Отмена
          </Button>
          <Button type="submit" loading={createContact.isPending || updateContact.isPending}>
            {contact ? "Сохранить" : "Создать"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
