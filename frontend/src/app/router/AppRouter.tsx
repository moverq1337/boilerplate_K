import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { CompaniesPage } from "@/pages/companies";
import { ContactsPage } from "@/pages/contacts";
import { DashboardPage } from "@/pages/dashboard";
import { DealsPage } from "@/pages/deals";
import { LoginPage } from "@/pages/login";
import { PaymentsPage } from "@/pages/payments";
import { TasksPage } from "@/pages/tasks";
import { UsersPage } from "@/pages/users";
import { AppShell } from "@/widgets/app-shell";
import { ProtectedRoute } from "./ProtectedRoute";

export function AppRouter() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route element={<ProtectedRoute />}>
          <Route element={<AppShell />}>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/deals" element={<DealsPage />} />
            <Route path="/companies" element={<CompaniesPage />} />
            <Route path="/contacts" element={<ContactsPage />} />
            <Route path="/tasks" element={<TasksPage />} />
            <Route path="/payments" element={<PaymentsPage />} />
            <Route path="/users" element={<UsersPage />} />
          </Route>
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
