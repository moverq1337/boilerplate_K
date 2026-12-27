import { useState } from "react";
import { Mail, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { useContactsQuery, type Contact } from "@/entities/contact";
import { useAuth } from "@/features/auth";
import { ContactFormModal, useContactMutations } from "@/features/contact-manage";
import { SendEmailModal } from "@/features/email-send";
import { Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { Drawer } from "@/shared/ui/Drawer";
import { EmptyState } from "@/shared/ui/EmptyState";
import { PageLoader } from "@/shared/ui/Spinner";
import { ActivityTimeline } from "@/widgets/activity-timeline";

export function ContactsPage() {
  const { can } = useAuth();
  const canEdit = can("contacts:write");

  const [search, setSearch] = useState("");
  const [modalOpen, setModalOpen] = useState(false);
  const [emailModalOpen, setEmailModalOpen] = useState(false);
  const [editingContact, setEditingContact] = useState<Contact | null>(null);
  const [selectedContact, setSelectedContact] = useState<Contact | null>(null);

  const { data, isLoading } = useContactsQuery({ page_size: 100, search: search.trim() || undefined });
  const { deleteContact } = useContactMutations();

  const contacts = data?.items ?? [];

  async function handleDelete(contact: Contact) {
    if (!window.confirm(`Удалить контакт "${contact.first_name} ${contact.last_name}"?`)) return;
    await deleteContact.mutateAsync(contact.id);
    if (selectedContact?.id === contact.id) setSelectedContact(null);
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Контакты</h1>
          <p className="text-sm text-slate-500">ЛПР и представители компаний с историей взаимодействия</p>
        </div>
        {canEdit && (
          <Button
            onClick={() => {
              setEditingContact(null);
              setModalOpen(true);
            }}
          >
            <Plus className="h-4 w-4" />
            Новый контакт
          </Button>
        )}
      </div>

      <div className="relative max-w-sm">
        <Search className="pointer-events-none absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Поиск по имени, email, телефону..."
          className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/20"
        />
      </div>

      {isLoading ? (
        <PageLoader />
      ) : contacts.length === 0 ? (
        <EmptyState title="Контактов пока нет" description="Добавьте контакт, чтобы вести историю звонков и писем." />
      ) : (
        <Card className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-sm">
              <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-4 py-3">Имя</th>
                  <th className="px-4 py-3">Компания</th>
                  <th className="px-4 py-3">Должность</th>
                  <th className="px-4 py-3">Email</th>
                  <th className="px-4 py-3">Телефон</th>
                  {canEdit && <th className="px-4 py-3 text-right">Действия</th>}
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 bg-white">
                {contacts.map((contact) => (
                  <tr key={contact.id} className="hover:bg-slate-50/80 transition-colors">
                    <td className="px-4 py-3">
                      <button
                        type="button"
                        onClick={() => setSelectedContact(contact)}
                        className="font-semibold text-slate-900 hover:text-indigo-600 cursor-pointer"
                      >
                        {contact.first_name} {contact.last_name}
                      </button>
                    </td>
                    <td className="px-4 py-3 text-slate-600">{contact.company_name || "-"}</td>
                    <td className="px-4 py-3 text-slate-600">{contact.position || "-"}</td>
                    <td className="px-4 py-3 text-slate-600">{contact.email || "-"}</td>
                    <td className="px-4 py-3 text-slate-600">{contact.phone || "-"}</td>
                    {canEdit && (
                      <td className="px-4 py-3 text-right">
                        <div className="inline-flex items-center gap-1">
                          <button
                            type="button"
                            onClick={() => {
                              setEditingContact(contact);
                              setModalOpen(true);
                            }}
                            className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-indigo-600 cursor-pointer"
                          >
                            <Pencil className="h-4 w-4" />
                          </button>
                          <button
                            type="button"
                            onClick={() => void handleDelete(contact)}
                            className="rounded-lg p-1.5 text-slate-400 hover:bg-rose-50 hover:text-rose-600 cursor-pointer"
                          >
                            <Trash2 className="h-4 w-4" />
                          </button>
                        </div>
                      </td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      )}

      <ContactFormModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        contact={editingContact}
      />

      <SendEmailModal
        open={emailModalOpen}
        onClose={() => setEmailModalOpen(false)}
        defaultTo={selectedContact?.email}
        entityType="contact"
        entityId={selectedContact?.id}
      />

      <Drawer
        open={Boolean(selectedContact)}
        onClose={() => setSelectedContact(null)}
        title={selectedContact ? `${selectedContact.first_name} ${selectedContact.last_name}`.trim() : ""}
        subtitle={selectedContact?.position || selectedContact?.company_name || "Карточка контакта"}
      >
        {selectedContact && (
          <div className="space-y-6">
            {can("activities:write") && (
              <div>
                <Button size="sm" variant="secondary" onClick={() => setEmailModalOpen(true)}>
                  <Mail className="h-3.5 w-3.5" />
                  Написать письмо (SMTP)
                </Button>
              </div>
            )}

            <dl className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 text-xs">
              <div>
                <dt className="text-slate-400">Компания</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedContact.company_name || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">Должность</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedContact.position || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">Email</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedContact.email || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">Телефон</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedContact.phone || "-"}</dd>
              </div>
              {selectedContact.notes && (
                <div className="col-span-2">
                  <dt className="text-slate-400">Заметки</dt>
                  <dd className="mt-0.5 text-slate-700 whitespace-pre-wrap">{selectedContact.notes}</dd>
                </div>
              )}
            </dl>

            <div className="border-t border-slate-200 pt-5">
              <ActivityTimeline entityType="contact" entityId={selectedContact.id} />
            </div>
          </div>
        )}
      </Drawer>
    </div>
  );
}
