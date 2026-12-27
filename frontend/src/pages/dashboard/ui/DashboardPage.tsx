import { RefreshCw } from "lucide-react";
import { useDashboardAnalyticsQuery } from "@/entities/analytics";
import { Button } from "@/shared/ui/Button";
import { EmptyState } from "@/shared/ui/EmptyState";
import { PageLoader } from "@/shared/ui/Spinner";
import { DashboardMetrics } from "@/widgets/dashboard-metrics";

export function DashboardPage() {
  const { data, isLoading, isError, refetch, isFetching } = useDashboardAnalyticsQuery();

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Дашборд</h1>
          <p className="text-sm text-slate-500">
            Сводка по воронке продаж, задачам и активности (кэш в Redis)
          </p>
        </div>
        <Button variant="secondary" size="sm" onClick={() => void refetch()} disabled={isFetching}>
          <RefreshCw className={`h-3.5 w-3.5 ${isFetching ? "animate-spin" : ""}`} />
          Обновить
        </Button>
      </div>

      {isLoading ? (
        <PageLoader />
      ) : isError || !data ? (
        <EmptyState
          title="Не удалось загрузить аналитику"
          description="Проверьте подключение к API и попробуйте снова."
          action={
            <Button size="sm" onClick={() => void refetch()}>
              Повторить
            </Button>
          }
        />
      ) : (
        <DashboardMetrics stats={data} />
      )}
    </div>
  );
}
