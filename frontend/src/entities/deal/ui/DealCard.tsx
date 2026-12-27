import { Building2, Calendar, User } from "lucide-react";
import { formatCurrency, formatDate } from "@/shared/lib/format";
import { Badge } from "@/shared/ui/Badge";
import type { Deal } from "../model/types";

interface DealCardProps {
  deal: Deal;
  draggable?: boolean;
  onClick?: () => void;
  onDragStart?: () => void;
}

export function DealCard({ deal, draggable = false, onClick, onDragStart }: DealCardProps) {
  return (
    <div
      draggable={draggable}
      onDragStart={onDragStart}
      onClick={onClick}
      className="group rounded-xl border border-slate-200 bg-white p-3.5 shadow-2xs transition hover:border-indigo-300 hover:shadow-sm cursor-pointer"
    >
      <div className="flex items-start justify-between gap-2">
        <p className="text-sm font-semibold text-slate-900 group-hover:text-indigo-700 leading-snug">
          {deal.title}
        </p>
        <Badge tone={deal.status === "won" ? "emerald" : deal.status === "lost" ? "rose" : "indigo"}>
          {deal.probability}%
        </Badge>
      </div>

      <p className="mt-2 text-base font-bold text-slate-900">
        {formatCurrency(deal.amount, deal.currency)}
      </p>

      <div className="mt-3 space-y-1 text-xs text-slate-500">
        {deal.company_name && (
          <div className="flex items-center gap-1.5 truncate">
            <Building2 className="h-3.5 w-3.5 shrink-0 text-slate-400" />
            <span className="truncate">{deal.company_name}</span>
          </div>
        )}
        {deal.owner_name && (
          <div className="flex items-center gap-1.5 truncate">
            <User className="h-3.5 w-3.5 shrink-0 text-slate-400" />
            <span className="truncate">{deal.owner_name}</span>
          </div>
        )}
        {deal.expected_close_date && (
          <div className="flex items-center gap-1.5">
            <Calendar className="h-3.5 w-3.5 shrink-0 text-slate-400" />
            <span>{formatDate(deal.expected_close_date)}</span>
          </div>
        )}
      </div>
    </div>
  );
}
