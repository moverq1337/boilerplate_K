import { Shield } from "lucide-react";
import { roleLabels, useUpdateUserMutation, useUsersQuery, type Role } from "@/entities/user";
import { useAuth } from "@/features/auth";
import { formatDate } from "@/shared/lib/format";
import { Badge } from "@/shared/ui/Badge";
import { Card } from "@/shared/ui/Card";
import { PageLoader } from "@/shared/ui/Spinner";

export function UsersPage() {
  const { user: currentUser, can } = useAuth();
  const canManageUsers = can("users:write");

  const { data, isLoading } = useUsersQuery({ page_size: 100 });
  const updateUser = useUpdateUserMutation();
  const users = data?.items ?? [];

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">Роли и команда (RBAC)</h1>
        <p className="text-sm text-slate-500">
          Управление правами доступа: Администратор, Менеджер, Наблюдатель
        </p>
      </div>

      {!canManageUsers && (
        <div className="flex items-center gap-2.5 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800">
          <Shield className="h-4 w-4 shrink-0" />
          <span>У вашей роли только просмотр. Изменять роли пользователей может только администратор.</span>
        </div>
      )}

      {isLoading ? (
        <PageLoader />
      ) : (
        <Card className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-sm">
              <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-4 py-3">Пользователь</th>
                  <th className="px-4 py-3">Email</th>
                  <th className="px-4 py-3">Роль</th>
                  <th className="px-4 py-3">Статус</th>
                  <th className="px-4 py-3">Создан</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 bg-white">
                {users.map((u) => {
                  const isSelf = u.id === currentUser?.id;
                  return (
                    <tr key={u.id}>
                      <td className="px-4 py-3 font-semibold text-slate-900">
                        {u.full_name} {isSelf && <span className="text-xs font-normal text-indigo-600">(вы)</span>}
                      </td>
                      <td className="px-4 py-3 text-slate-600">{u.email}</td>
                      <td className="px-4 py-3">
                        {canManageUsers && !isSelf ? (
                          <select
                            value={u.role}
                            onChange={(e) =>
                              updateUser.mutate({ id: u.id, payload: { role: e.target.value as Role } })
                            }
                            className="rounded-md border border-slate-300 bg-white px-2.5 py-1 text-xs font-medium text-slate-700"
                          >
                            <option value="admin">{roleLabels.admin}</option>
                            <option value="manager">{roleLabels.manager}</option>
                            <option value="viewer">{roleLabels.viewer}</option>
                          </select>
                        ) : (
                          <Badge tone={u.role === "admin" ? "indigo" : u.role === "manager" ? "emerald" : "slate"}>
                            {roleLabels[u.role]}
                          </Badge>
                        )}
                      </td>
                      <td className="px-4 py-3">
                        {canManageUsers && !isSelf ? (
                          <button
                            type="button"
                            onClick={() =>
                              updateUser.mutate({ id: u.id, payload: { is_active: !u.is_active } })
                            }
                            className="cursor-pointer"
                          >
                            <Badge tone={u.is_active ? "emerald" : "rose"}>
                              {u.is_active ? "Активен" : "Отключен"}
                            </Badge>
                          </button>
                        ) : (
                          <Badge tone={u.is_active ? "emerald" : "rose"}>
                            {u.is_active ? "Активен" : "Отключен"}
                          </Badge>
                        )}
                      </td>
                      <td className="px-4 py-3 text-slate-500">{formatDate(u.created_at)}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </Card>
      )}
    </div>
  );
}
