import { useState } from "react";
import { DealCard, type Deal, type PipelineStage } from "@/entities/deal";
import { cn } from "@/shared/lib/cn";
import { formatCurrency } from "@/shared/lib/format";

interface DealsKanbanProps {
  stages: PipelineStage[];
  deals: Deal[];
  canEdit: boolean;
  onSelectDeal: (deal: Deal) => void;
  onMoveStage: (dealId: string, stageId: string) => void;
}

export function DealsKanban({
  stages,
  deals,
  canEdit,
  onSelectDeal,
  onMoveStage,
}: DealsKanbanProps) {
  const [draggedDealId, setDraggedDealId] = useState<string | null>(null);
  const [dragOverStageId, setDragOverStageId] = useState<string | null>(null);

  return (
    <div className="flex gap-4 overflow-x-auto pb-4">
      {stages.map((stage) => {
        const stageDeals = deals.filter((d) => d.stage_id === stage.id);
        const total = stageDeals.reduce((acc, d) => acc + d.amount, 0);
        const isOver = dragOverStageId === stage.id;

        return (
          <div
            key={stage.id}
            onDragOver={(e) => {
              if (!canEdit) return;
              e.preventDefault();
              setDragOverStageId(stage.id);
            }}
            onDragLeave={() => {
              if (dragOverStageId === stage.id) setDragOverStageId(null);
            }}
            onDrop={(e) => {
              e.preventDefault();
              setDragOverStageId(null);
              if (canEdit && draggedDealId) {
                const dragged = deals.find((d) => d.id === draggedDealId);
                if (dragged && dragged.stage_id !== stage.id) {
                  onMoveStage(draggedDealId, stage.id);
                }
              }
              setDraggedDealId(null);
            }}
            className={cn(
              "w-72 shrink-0 rounded-2xl border bg-slate-100/80 p-3 flex flex-col transition-colors",
              isOver ? "border-indigo-400 bg-indigo-50/50" : "border-slate-200/80"
            )}
          >
            <div className="mb-3 px-1">
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2 min-w-0">
                  <span
                    className="h-2.5 w-2.5 rounded-full shrink-0"
                    style={{ backgroundColor: stage.color }}
                  />
                  <h3 className="truncate text-sm font-semibold text-slate-900">{stage.name}</h3>
                </div>
                <span className="rounded-full bg-white px-2 py-0.5 text-xs font-semibold text-slate-600 border border-slate-200">
                  {stageDeals.length}
                </span>
              </div>
              <p className="mt-1 text-xs font-medium text-slate-500">{formatCurrency(total)}</p>
            </div>

            <div className="space-y-2.5 flex-1 min-h-[120px]">
              {stageDeals.map((deal) => (
                <DealCard
                  key={deal.id}
                  deal={deal}
                  draggable={canEdit}
                  onDragStart={() => setDraggedDealId(deal.id)}
                  onClick={() => onSelectDeal(deal)}
                />
              ))}
              {stageDeals.length === 0 && (
                <div className="rounded-xl border border-dashed border-slate-300/80 p-4 text-center text-xs text-slate-400">
                  {canEdit ? "Перетащите сделку сюда" : "Нет сделок"}
                </div>
              )}
            </div>
          </div>
        );
      })}
    </div>
  );
}
