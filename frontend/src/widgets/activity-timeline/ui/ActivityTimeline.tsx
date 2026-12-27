import { Calendar, Mail, MessageSquare, Phone, Sparkles } from "lucide-react";
import { useActivitiesQuery, type ActivityEntityType, type ActivityType } from "@/entities/activity";
import { AddActivityForm } from "@/features/activity-create";
import { useAuth } from "@/features/auth";
import { formatDateTime } from "@/shared/lib/format";
import { Spinner } from "@/shared/ui/Spinner";

interface ActivityTimelineProps {
  entityType: ActivityEntityType;
  entityId: string;
}

const iconByType: Record<ActivityType, typeof MessageSquare> = {
  note: MessageSquare,
  call: Phone,
  email: Mail,
  meeting: Calendar,
  system: Sparkles,
};

export function ActivityTimeline({ entityType, entityId }: ActivityTimelineProps) {
  const { can } = useAuth();
  const { data, isLoading } = useActivitiesQuery({
    entity_type: entityType,
    entity_id: entityId,
    page_size: 50,
  });

  const items = data?.items ?? [];

  return (
    <div className="space-y-4">
      <h3 className="text-sm font-semibold text-slate-900">История активности</h3>

      {can("activities:write") && <AddActivityForm entityType={entityType} entityId={entityId} />}

      {isLoading ? (
        <div className="flex justify-center py-6">
          <Spinner />
        </div>
      ) : items.length === 0 ? (
        <p className="text-xs text-slate-500 py-4 text-center">Записей пока нет</p>
      ) : (
        <ol className="space-y-3">
          {items.map((item) => {
            const Icon = iconByType[item.type] ?? MessageSquare;
            return (
              <li
                key={item.id}
                className="flex gap-3 rounded-xl border border-slate-200/80 bg-white p-3"
              >
                <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-indigo-50 text-indigo-600">
                  <Icon className="h-3.5 w-3.5" />
                </div>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between gap-2">
                    <p className="text-xs font-semibold text-slate-900">{item.title}</p>
                    <span className="text-[11px] text-slate-400 shrink-0">
                      {formatDateTime(item.created_at)}
                    </span>
                  </div>
                  {item.body && <p className="mt-1 text-xs text-slate-600 whitespace-pre-wrap">{item.body}</p>}
                  {item.author_name && (
                    <p className="mt-1.5 text-[11px] text-slate-400">Автор: {item.author_name}</p>
                  )}
                </div>
              </li>
            );
          })}
        </ol>
      )}
    </div>
  );
}
