import { AlertTriangle, Building2, CheckSquare, DollarSign, TrendingUp, Users } from "lucide-react";
import type { DashboardAnalytics } from "@/entities/analytics";
import { TaskPriorityBadge } from "@/entities/task";
import { formatCurrency, formatDate, formatDateTime, isPastDate } from "@/shared/lib/format";
import { Card } from "@/shared/ui/Card";

interface DashboardMetricsProps {
  stats: DashboardAnalytics;
}

export function DashboardMetrics({ stats }: DashboardMetricsProps) {
  const maxStageAmount = Math.max(...stats.funnel.map((s) => s.total_amount), 1);

  const kpis = [
    {
      label: "Активная воронка",
      value: formatCurrency(stats.pipeline_value),
      sub: `${stats.open_deals} открытых сделок`,
      icon: TrendingUp,
      color: "text-indigo-600 bg-indigo-50",
    },
    {
      label: "Выигранная выручка",
      value: formatCurrency(stats.won_revenue),
      sub: `${stats.won_deals} выиграно / конверсия ${stats.conversion_rate}%`,
      icon: DollarSign,
      color: "text-emerald-600 bg-emerald-50",
    },
    {
      label: "Открытые задачи",
      value: String(stats.open_tasks),
      sub: stats.overdue_tasks > 0 ? `Просрочено: ${stats.overdue_tasks}` : "Без просрочек",
      icon: stats.overdue_tasks > 0 ? AlertTriangle : CheckSquare,
      color: stats.overdue_tasks > 0 ? "text-rose-600 bg-rose-50" : "text-sky-600 bg-sky-50",
    },
    {
      label: "Клиентская база",
      value: `${stats.total_companies} / ${stats.total_contacts}`,
      sub: "Компаний / Контактов",
      icon: Building2,
      color: "text-amber-600 bg-amber-50",
    },
  ];

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {kpis.map((kpi) => {
          const Icon = kpi.icon;
          return (
            <Card key={kpi.label} className="p-5">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <p className="text-xs font-medium text-slate-500">{kpi.label}</p>
                  <p className="mt-2 text-2xl font-bold text-slate-900">{kpi.value}</p>
                  <p className="mt-1 text-xs text-slate-500">{kpi.sub}</p>
                </div>
                <div className={`rounded-xl p-2.5 ${kpi.color}`}>
                  <Icon className="h-5 w-5" />
                </div>
              </div>
            </Card>
          );
        })}
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <Card className="p-5 lg:col-span-2">
          <div className="flex items-center justify-between mb-4">
            <div>
              <h2 className="text-sm font-semibold text-slate-900">Воронка продаж по этапам</h2>
              <p className="text-xs text-slate-500">Распределение сделок и объема по стадиям</p>
            </div>
            <span className="text-xs text-slate-400">Всего сделок: {stats.total_deals}</span>
          </div>

          <div className="space-y-3.5">
            {stats.funnel.map((stage) => {
              const pct = Math.max(4, Math.round((stage.total_amount / maxStageAmount) * 100));
              return (
                <div key={stage.stage_id} className="space-y-1.5">
                  <div className="flex items-center justify-between text-xs">
                    <div className="flex items-center gap-2 font-medium text-slate-800">
                      <span
                        className="h-2.5 w-2.5 rounded-full"
                        style={{ backgroundColor: stage.color }}
                      />
                      <span>{stage.stage_name}</span>
                      <span className="text-slate-400">({stage.deals_count})</span>
                    </div>
                    <span className="font-semibold text-slate-900">
                      {formatCurrency(stage.total_amount)}
                    </span>
                  </div>
                  <div className="h-2.5 w-full rounded-full bg-slate-100 overflow-hidden">
                    <div
                      className="h-full rounded-full transition-all"
                      style={{
                        width: stage.total_amount > 0 ? `${pct}%` : "0%",
                        backgroundColor: stage.color,
                      }}
                    />
                  </div>
                </div>
              );
            })}
          </div>
        </Card>

        <Card className="p-5">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-semibold text-slate-900">Ближайшие задачи</h2>
            <Users className="h-4 w-4 text-slate-400" />
          </div>
          {stats.upcoming_tasks.length === 0 ? (
            <p className="text-xs text-slate-500 py-8 text-center">Все задачи выполнены</p>
          ) : (
            <ul className="space-y-3">
              {stats.upcoming_tasks.map((task) => {
                const overdue = isPastDate(task.due_date);
                return (
                  <li key={task.id} className="rounded-lg border border-slate-100 bg-slate-50/70 p-3">
                    <div className="flex items-start justify-between gap-2">
                      <p className="text-xs font-semibold text-slate-900 leading-snug">{task.title}</p>
                      <TaskPriorityBadge priority={task.priority} />
                    </div>
                    <div className="mt-1.5 flex items-center justify-between text-[11px]">
                      <span className="text-slate-500">{task.assignee_name || "-"}</span>
                      <span className={overdue ? "font-semibold text-rose-600" : "text-slate-500"}>
                        {overdue ? "Просрочено: " : "Срок: "}
                        {formatDate(task.due_date)}
                      </span>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </Card>
      </div>

      <Card className="p-5">
        <h2 className="text-sm font-semibold text-slate-900 mb-4">Последняя активность</h2>
        {stats.recent_activities.length === 0 ? (
          <p className="text-xs text-slate-500 py-6 text-center">Пока нет записей активности</p>
        ) : (
          <div className="divide-y divide-slate-100">
            {stats.recent_activities.map((act) => (
              <div key={act.id} className="py-3 flex items-start justify-between gap-4">
                <div className="min-w-0">
                  <p className="text-sm font-medium text-slate-900">{act.title}</p>
                  {act.body && <p className="text-xs text-slate-600 mt-0.5">{act.body}</p>}
                  <p className="text-[11px] text-slate-400 mt-1">
                    {act.author_name || "Система"} - {act.entity_type}
                  </p>
                </div>
                <span className="text-xs text-slate-400 shrink-0">{formatDateTime(act.created_at)}</span>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}
