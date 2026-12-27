import { useState } from "react";
import { CreditCard, Kanban, Pencil, Plus, Search, Table as TableIcon, Trash2 } from "lucide-react";
import { useDealsQuery, useDealStagesQuery, type Deal } from "@/entities/deal";
import { useAuth } from "@/features/auth";
import { DealFormModal, useDealMutations } from "@/features/deal-manage";
import { PaymentFormModal } from "@/features/payment-manage";
import { formatCurrency, formatDate } from "@/shared/lib/format";
import { Badge } from "@/shared/ui/Badge";
import { Button } from "@/shared/ui/Button";
import { Drawer } from "@/shared/ui/Drawer";
import { EmptyState } from "@/shared/ui/EmptyState";
import { PageLoader } from "@/shared/ui/Spinner";
import { ActivityTimeline } from "@/widgets/activity-timeline";
import { DealsKanban } from "@/widgets/deals-kanban";
import { DealsTable } from "@/widgets/deals-table";

export function DealsPage() {
  const { can } = useAuth();
  const canEdit = can("deals:write");

  const [view, setView] = useState<"kanban" | "table">("kanban");
  const [search, setSearch] = useState("");
  const [modalOpen, setModalOpen] = useState(false);
  const [paymentModalOpen, setPaymentModalOpen] = useState(false);
  const [editingDeal, setEditingDeal] = useState<Deal | null>(null);
  const [selectedDeal, setSelectedDeal] = useState<Deal | null>(null);

  const { data: stages = [], isLoading: stagesLoading } = useDealStagesQuery();
  const { data: dealsPage, isLoading: dealsLoading } = useDealsQuery({
    page_size: 100,
    search: search.trim() || undefined,
  });
  const { moveStage, deleteDeal } = useDealMutations();

  const deals = dealsPage?.items ?? [];

  function handleMoveStage(dealId: string, stageId: string) {
    moveStage.mutate({ id: dealId, stage_id: stageId });
    if (selectedDeal?.id === dealId) {
      const nextStage = stages.find((s) => s.id === stageId);
      setSelectedDeal((prev) =>
        prev
          ? {
              ...prev,
              stage_id: stageId,
              stage: nextStage ?? prev.stage,
              probability: nextStage?.probability ?? prev.probability,
            }
          : null
      );
    }
  }

  async function handleDelete(deal: Deal) {
    if (!window.confirm(`Удалить сделку "${deal.title}"?`)) return;
    await deleteDeal.mutateAsync(deal.id);
    if (selectedDeal?.id === deal.id) setSelectedDeal(null);
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Сделки и воронка</h1>
          <p className="text-sm text-slate-500">
            Перетаскивайте карточки между этапами или переключайтесь на табличный вид
          </p>
        </div>

        <div className="flex items-center gap-2">
          <div className="inline-flex rounded-lg border border-slate-200 bg-white p-0.5">
            <button
              type="button"
              onClick={() => setView("kanban")}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium cursor-pointer transition ${
                view === "kanban" ? "bg-indigo-600 text-white" : "text-slate-600 hover:text-slate-900"
              }`}
            >
              <Kanban className="h-3.5 w-3.5" />
              Канбан
            </button>
            <button
              type="button"
              onClick={() => setView("table")}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium cursor-pointer transition ${
                view === "table" ? "bg-indigo-600 text-white" : "text-slate-600 hover:text-slate-900"
              }`}
            >
              <TableIcon className="h-3.5 w-3.5" />
              Таблица
            </button>
          </div>

          {canEdit && (
            <Button
              onClick={() => {
                setEditingDeal(null);
                setModalOpen(true);
              }}
            >
              <Plus className="h-4 w-4" />
              Новая сделка
            </Button>
          )}
        </div>
      </div>

      <div className="relative max-w-sm">
        <Search className="pointer-events-none absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Поиск по названию сделки..."
          className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/20"
        />
      </div>

      {stagesLoading || dealsLoading ? (
        <PageLoader />
      ) : deals.length === 0 && view === "table" ? (
        <EmptyState
          title="Сделки не найдены"
          description="Создайте первую сделку или измените условия поиска."
        />
      ) : view === "kanban" ? (
        <DealsKanban
          stages={stages}
          deals={deals}
          canEdit={canEdit}
          onSelectDeal={setSelectedDeal}
          onMoveStage={handleMoveStage}
        />
      ) : (
        <DealsTable
          deals={deals}
          stages={stages}
          canEdit={canEdit}
          onSelectDeal={setSelectedDeal}
          onEditDeal={(deal) => {
            setEditingDeal(deal);
            setModalOpen(true);
          }}
          onDeleteDeal={(deal) => void handleDelete(deal)}
          onMoveStage={handleMoveStage}
        />
      )}

      <DealFormModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        deal={editingDeal}
      />

      <PaymentFormModal
        open={paymentModalOpen}
        onClose={() => setPaymentModalOpen(false)}
        defaultDealId={selectedDeal?.id}
        defaultAmount={selectedDeal?.amount}
        defaultDescription={selectedDeal ? `Оплата по сделке "${selectedDeal.title}"` : undefined}
      />

      <Drawer
        open={Boolean(selectedDeal)}
        onClose={() => setSelectedDeal(null)}
        title={selectedDeal?.title ?? ""}
        subtitle={selectedDeal ? formatCurrency(selectedDeal.amount, selectedDeal.currency) : undefined}
      >
        {selectedDeal && (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <Badge tone={selectedDeal.status === "won" ? "emerald" : selectedDeal.status === "lost" ? "rose" : "indigo"}>
                  {selectedDeal.stage?.name ?? selectedDeal.status}
                </Badge>
                <span className="text-xs text-slate-500">Вероятность: {selectedDeal.probability}%</span>
              </div>

              {canEdit && (
                <div className="flex items-center gap-2">
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() => setPaymentModalOpen(true)}
                  >
                    <CreditCard className="h-3.5 w-3.5" />
                    Счет ЮKassa
                  </Button>
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() => {
                      setEditingDeal(selectedDeal);
                      setModalOpen(true);
                    }}
                  >
                    <Pencil className="h-3.5 w-3.5" />
                    Изменить
                  </Button>
                  <Button
                    size="sm"
                    variant="danger"
                    onClick={() => void handleDelete(selectedDeal)}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </Button>
                </div>
              )}
            </div>

            {canEdit && (
              <div>
                <label className="block text-xs font-medium text-slate-500 mb-1">Этап воронки</label>
                <select
                  value={selectedDeal.stage_id}
                  onChange={(e) => handleMoveStage(selectedDeal.id, e.target.value)}
                  className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                >
                  {stages.map((st) => (
                    <option key={st.id} value={st.id}>
                      {st.name} ({st.probability}%)
                    </option>
                  ))}
                </select>
              </div>
            )}

            <dl className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 text-xs">
              <div>
                <dt className="text-slate-400">Компания</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedDeal.company_name || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">Контакт</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedDeal.contact_name || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">Ответственный</dt>
                <dd className="mt-0.5 font-medium text-slate-900">{selectedDeal.owner_name || "-"}</dd>
              </div>
              <div>
                <dt className="text-slate-400">План закрытия</dt>
                <dd className="mt-0.5 font-medium text-slate-900">
                  {formatDate(selectedDeal.expected_close_date)}
                </dd>
              </div>
            </dl>

            {selectedDeal.description && (
              <div>
                <h3 className="text-xs font-semibold uppercase tracking-wider text-slate-400 mb-1">
                  Описание
                </h3>
                <p className="text-sm text-slate-700 whitespace-pre-wrap">{selectedDeal.description}</p>
              </div>
            )}

            <div className="border-t border-slate-200 pt-5">
              <ActivityTimeline entityType="deal" entityId={selectedDeal.id} />
            </div>
          </div>
        )}
      </Drawer>
    </div>
  );
}
