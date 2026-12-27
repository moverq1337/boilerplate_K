import { NavLink, Outlet } from "react-router-dom";
import {
  Building2,
  CheckSquare,
  CreditCard,
  Kanban,
  LayoutDashboard,
  LogOut,
  ShieldCheck,
  Users,
} from "lucide-react";
import { roleLabels } from "@/entities/user";
import { useAuth } from "@/features/auth";
import { cn } from "@/shared/lib/cn";
import { Badge } from "@/shared/ui/Badge";

const navItems = [
  { to: "/", label: "Дашборд", icon: LayoutDashboard, end: true },
  { to: "/deals", label: "Сделки", icon: Kanban },
  { to: "/companies", label: "Компании", icon: Building2 },
  { to: "/contacts", label: "Контакты", icon: Users },
  { to: "/tasks", label: "Задачи", icon: CheckSquare },
  { to: "/payments", label: "Оплаты (ЮKassa)", icon: CreditCard },
  { to: "/users", label: "Роли и команда", icon: ShieldCheck },
];

export function AppShell() {
  const { user, logout } = useAuth();

  return (
    <div className="min-h-screen flex bg-slate-50">
      <aside className="w-64 shrink-0 border-r border-slate-200 bg-white flex flex-col">
        <div className="h-16 px-5 flex items-center gap-2.5 border-b border-slate-200">
          <div className="h-8 w-8 rounded-lg bg-indigo-600 text-white font-bold text-sm flex items-center justify-center shadow-xs">
            P
          </div>
          <div>
            <p className="text-sm font-bold text-slate-900 leading-none">PulseCRM</p>
            <p className="text-[11px] text-slate-500 mt-0.5">Go + React FSD</p>
          </div>
        </div>

        <nav className="flex-1 px-3 py-4 space-y-1">
          {navItems.map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  "flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-indigo-50 text-indigo-700"
                    : "text-slate-600 hover:bg-slate-100 hover:text-slate-900"
                )
              }
            >
              <Icon className="h-4 w-4 shrink-0" />
              <span>{label}</span>
            </NavLink>
          ))}
        </nav>

        <div className="border-t border-slate-200 p-4">
          <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold text-slate-900">{user?.full_name}</p>
              <p className="truncate text-xs text-slate-500">{user?.email}</p>
            </div>
            <button
              type="button"
              onClick={() => void logout()}
              title="Выйти"
              className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 cursor-pointer"
            >
              <LogOut className="h-4 w-4" />
            </button>
          </div>
          {user && (
            <div className="mt-2.5">
              <Badge tone={user.role === "admin" ? "indigo" : user.role === "manager" ? "emerald" : "slate"}>
                {roleLabels[user.role]}
              </Badge>
            </div>
          )}
        </div>
      </aside>

      <main className="flex-1 min-w-0 overflow-x-hidden">
        <div className="mx-auto max-w-7xl px-6 py-6">
          <Outlet />
        </div>
      </main>
    </div>
  );
}
