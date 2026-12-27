import { Navigate, useNavigate } from "react-router-dom";
import { LoginForm, useAuth } from "@/features/auth";
import { Card } from "@/shared/ui/Card";

export function LoginPage() {
  const { isAuthenticated } = useAuth();
  const navigate = useNavigate();

  if (isAuthenticated) {
    return <Navigate to="/" replace />;
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-slate-50 via-indigo-50/40 to-slate-100 px-4">
      <div className="w-full max-w-md space-y-6">
        <div className="text-center">
          <div className="mx-auto h-12 w-12 rounded-2xl bg-indigo-600 text-white font-bold text-xl flex items-center justify-center shadow-sm">
            P
          </div>
          <h1 className="mt-4 text-2xl font-bold tracking-tight text-slate-900">PulseCRM</h1>
          <p className="mt-1 text-sm text-slate-500">
            CRM Boilerplate: Go + Gin + GORM + React FSD
          </p>
        </div>

        <Card className="p-6 shadow-sm">
          <LoginForm onSuccess={() => navigate("/", { replace: true })} />
        </Card>
      </div>
    </div>
  );
}
