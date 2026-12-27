import { Pencil, Trash2 } from "lucide-react";
import type { Deal, PipelineStage } from "@/entities/deal";
import { formatCurrency, formatDate } from "@/shared/lib/format";
import { Badge } from "@/shared/ui/Badge";
import { Card } from "@/shared/ui/Card";

interface DealsTableProps {
  deals: Deal[];
  stages: PipelineStage[];
  canEdit: boolean;
  onSelectDeal: (deal: Deal) => void;
  onEditDeal: (deal: Deal) => void;
  onDeleteDeal: (deal: Deal) => void;
  onMoveStage: (dealId: string, stageId: string) => void;
}

export function DealsTable({
  deals,
  stages,
  canEdit,
  onSelectDeal,
  onEditDeal,
  onDeleteDeal,
  onMoveStage,
}: DealsTableProps) {
  return (
    <Card className="overflow-hidden">
      <div className="overflow-x-auto">
        <table className="min-w-full divide-y divide-slate-200 text-sm">
          <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-500">
            <tr>
              <th className="px-4 py-3">Сделка</th>
              <th className="px-4 py-3">Компания</th>
              <th className="px-4 py-3">Этап</th>
              <th className="px-4 py-3">Сумма</th>
              <th className="px-4 py-3">Ответственный</th>
              <th className="px-4 py-3">План закрытия</th>
              {canEdit && <th className="px-4 py-3 text-right">Действия</th>}
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 bg-white">
            {deals.map((deal) => (
              <tr key={deal.id} className="hover:bg-slate-50/80 transition-colors">
                <td className="px-4 py-3">
                  <button
                    type="button"
                    onClick={() => onSelectDeal(deal)}
                    className="font-semibold text-slate-900 hover:text-indigo-600 text-left cursor-pointer"
                  >
                    {deal.title}
                  </button>
                  <div className="mt-0.5 text-xs text-slate-500">Вероятность: {deal.probability}%</div>
                </td>
                <td className="px-4 py-3 text-slate-600">{deal.company_name || "-"}</td>
                <td className="px-4 py-3">
                  {canEdit ? (
                    <select
                      value={deal.stage_id}
                      onChange={(e) => onMoveStage(deal.id, e.target.value)}
                      className="rounded-md border border-slate-200 bg-white px-2 py-1 text-xs font-medium text-slate-700 focus:border-indigo-500 focus:outline-none"
                    >
                      {stages.map((st) => (
                        <option key={st.id} value={st.id}>
                          {st.name}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <Badge tone={deal.status === "won" ? "emerald" : deal.status === "lost" ? "rose" : "indigo"}>
                      {deal.stage?.name || deal.status}
                    </Badge>
                  )}
                </td>
                <td className="px-4 py-3 font-semibold text-slate-900">
                  {formatCurrency(deal.amount, deal.currency)}
                </td>
                <td className="px-4 py-3 text-slate-600">{deal.owner_name || "-"}</td>
                <td className="px-4 py-3 text-slate-500">{formatDate(deal.expected_close_date)}</td>
                {canEdit && (
                  <td className="px-4 py-3 text-right">
                    <div className="inline-flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() => onEditDeal(deal)}
                        className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-indigo-600 cursor-pointer"
                        title="Редактировать"
                      >
                        <Pencil className="h-4 w-4" />
                      </button>
                      <button
                        type="button"
                        onClick={() => onDeleteDeal(deal)}
                        className="rounded-lg p-1.5 text-slate-400 hover:bg-rose-50 hover:text-rose-600 cursor-pointer"
                        title="Удалить"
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
  );
}
