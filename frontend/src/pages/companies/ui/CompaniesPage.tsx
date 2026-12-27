import { useState } from "react";
import { Building2, Globe, Pencil, Phone, Plus, Search, Trash2 } from "lucide-react";
import { useCompaniesQuery, type Company } from "@/entities/company";
import { useContactsQuery } from "@/entities/contact";
import { useAuth } from "@/features/auth";
import { CompanyFormModal, useCompanyMutations } from "@/features/company-manage";
import { Badge } from "@/shared/ui/Badge";
import { Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { Drawer } from "@/shared/ui/Drawer";
import { EmptyState } from "@/shared/ui/EmptyState";
import { PageLoader } from "@/shared/ui/Spinner";
import { ActivityTimeline } from "@/widgets/activity-timeline";

export function CompaniesPage() {
  const { can } = useAuth();
  const canEdit = can("companies:write");

  const [search, setSearch] = useState("");
  const [modalOpen, setModalOpen] = useState(false);
  const [editingCompany, setEditingCompany] = useState<Company | null>(null);
  const [selectedCompany, setSelectedCompany] = useState<Company | null>(null);

  const { data, isLoading } = useCompaniesQuery({ page_size: 100, search: search.trim() || undefined });
  const { data: linkedContacts } = useContactsQuery(
    { company_id: selectedCompany?.id, page_size: 50 },
    Boolean(selectedCompany)
  );
  const { deleteCompany } = useCompanyMutations();

  const companies = data?.items ?? [];

  async function handleDelete(company: Company) {
    if (!window.confirm(`Удалить компанию "${company.name}"?`)) return;
    await deleteCompany.mutateAsync(company.id);
    if (selectedCompany?.id === company.id) setSelectedCompany(null);
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Компании</h1>
          <p className="text-sm text-slate-500">Карточки клиентов, контакты и история коммуникаций</p>
        </div>
        {canEdit && (
          <Button
            onClick={() => {
              setEditingCompany(null);
              setModalOpen(true);
            }}
          >
            <Plus className="h-4 w-4" />
            Новая компания
          </Button>
        )}
      </div>

      <div className="relative max-w-sm">
        <Search className="pointer-events-none absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Поиск по названию, отрасли, телефону..."
          className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/20"
        />
      </div>

      {isLoading ? (
        <PageLoader />
      ) : companies.length === 0 ? (
        <EmptyState title="Компаний пока нет" description="Добавьте первую компанию в базу CRM." />
      ) : (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          {companies.map((company) => (
            <Card
              key={company.id}
              onClick={() => setSelectedCompany(company)}
              className="p-5 hover:border-indigo-300 hover:shadow-sm transition cursor-pointer flex flex-col justify-between"
            >
              <div>
                <div className="flex items-start justify-between gap-2">
                  <div className="flex items-center gap-2.5 min-w-0">
                    <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-indigo-50 text-indigo-600">
                      <Building2 className="h-4 w-4" />
                    </div>
                    <div className="min-w-0">
                      <h3 className="truncate text-sm font-semibold text-slate-900">{company.name}</h3>
                      <p className="truncate text-xs text-slate-500">{company.industry || "Без отрасли"}</p>
                    </div>
                  </div>
                </div>

                <div className="mt-4 space-y-1.5 text-xs text-slate-600">
                  {company.phone && (
                    <div className="flex items-center gap-2">
                      <Phone className="h-3.5 w-3.5 text-slate-400" />
                      <span>{company.phone}</span>
                    </div>
                  )}
                  {company.website && (
                    <div className="flex items-center gap-2 truncate">
                      <Globe className="h-3.5 w-3.5 text-slate-400 shrink-0" />
                      <span className="truncate">{company.website}</span>
                    </div>
                  )}
                </div>
              </div>

              <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3">
                <div className="flex items-center gap-2">
                  <Badge tone="slate">Контактов: {company.contacts_count}</Badge>
                  <Badge tone="indigo">Сделок: {company.deals_count}</Badge>
                </div>
                <span className="text-[11px] text-slate-400">{company.owner_name}</span>
              </div>
            </Card>
          ))}
        </div>
      )}

      <CompanyFormModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        company={editingCompany}
      />

      <Drawer
        open={Boolean(selectedCompany)}
        onClose={() => setSelectedCompany(null)}
        title={selectedCompany?.name ?? ""}
        subtitle={selectedCompany?.industry || "Карточка компании"}
      >
        {selectedCompany && (
          <div className="space-y-6">
            {canEdit && (
              <div className="flex items-center gap-2">
                <Button
                  size="sm"
                  variant="secondary"
                  onClick={() => {
                    setEditingCompany(selectedCompany);
                    setModalOpen(true);
                  }}
                >
                  <Pencil className="h-3.5 w-3.5" />
                  Редактировать
                </Button>
                <Button size="sm" variant="danger" onClick={() => void handleDelete(selectedCompany)}>
                  <Trash2 className="h-3.5 w-3.5" />
                  Удалить
                </Button>
              </div>
            )}

            <dl className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 text-xs">
              <div>
                <dt className="text-slate-400">Телефон</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedCompany.phone || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">Сайт</dt>
                <dd className="mt-0.5 font-medium text-slate-900 truncate">{selectedCompany.website || "-"}</dd>
              </div>
              <div className="col-span-2">
                <dt className="text-slate-400">Адрес</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedCompany.address || "-"}</dd>
              </div>
              {selectedCompany.notes && (
                <div className="col-span-2">
                  <dt className="text-slate-400">Заметки</dt>
                  <dd className="mt-0.5 text-slate-700 whitespace-pre-wrap">{selectedCompany.notes}</dd>
                </div>
              )}
            </dl>

            <div>
              <h3 className="text-sm font-semibold text-slate-900 mb-2">
                Связанные контакты ({linkedContacts?.items.length ?? 0})
              </h3>
              {(linkedContacts?.items ?? []).length === 0 ? (
                <p className="text-xs text-slate-500">Контактов в этой компании пока нет</p>
              ) : (
                <ul className="space-y-2">
                  {(linkedContacts?.items ?? []).map((ct) => (
                    <li
                      key={ct.id}
                      className="rounded-lg border border-slate-200 px-3 py-2 text-xs flex items-center justify-between"
                    >
                      <div>
                        <p className="font-semibold text-slate-900">
                          {ct.first_name} {ct.last_name}
                        </p>
                        <p className="text-slate-500">{ct.position || ct.email || "-"}</p>
                      </div>
                      <span className="text-slate-500">{ct.phone}</span>
                    </li>
                  ))}
                </ul>
              )}
            </div>

            <div className="border-t border-slate-200 pt-5">
              <ActivityTimeline entityType="company" entityId={selectedCompany.id} />
            </div>
          </div>
        )}
      </Drawer>
    </div>
  );
}
