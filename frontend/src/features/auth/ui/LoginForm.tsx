import { useState, type FormEvent } from "react";
import { ApiError } from "@/shared/api/httpClient";
import { Button } from "@/shared/ui/Button";
import { Input } from "@/shared/ui/Input";
import { useAuth } from "../model/useAuth";

interface LoginFormProps {
  onSuccess?: () => void;
}

const demoAccounts = [
  { label: "Admin", email: "admin@crm.local", pass: "Admin123!" },
  { label: "Manager", email: "manager@crm.local", pass: "Manager123!" },
  { label: "Viewer", email: "viewer@crm.local", pass: "Viewer123!" },
];

export function LoginForm({ onSuccess }: LoginFormProps) {
  const { login, register } = useAuth();
  const [mode, setMode] = useState<"login" | "register">("login");
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("admin@crm.local");
  const [password, setPassword] = useState("Admin123!");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      if (mode === "login") {
        await login(email, password);
      } else {
        await register(fullName, email, password);
      }
      onSuccess?.();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Не удалось выполнить вход");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-5">
      <form onSubmit={handleSubmit} className="space-y-4">
        {mode === "register" && (
          <Input
            label="Имя и фамилия"
            value={fullName}
            onChange={(e) => setFullName(e.target.value)}
            placeholder="Алексей Смирнов"
            required
          />
        )}
        <Input
          label="Email"
          type="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="you@company.com"
          required
        />
        <Input
          label="Пароль"
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder="Минимум 8 символов"
          required
        />

        {error && (
          <div className="rounded-lg bg-rose-50 px-3 py-2 text-xs text-rose-700 border border-rose-200">
            {error}
          </div>
        )}

        <Button type="submit" loading={loading} className="w-full" size="lg">
          {mode === "login" ? "Войти в CRM" : "Создать аккаунт"}
        </Button>
      </form>

      {mode === "login" && (
        <div className="border-t border-slate-200 pt-4">
          <p className="text-xs font-medium text-slate-500 mb-2">Демо-роли (после seed):</p>
          <div className="grid grid-cols-3 gap-2">
            {demoAccounts.map((acc) => (
              <button
                key={acc.email}
                type="button"
                onClick={() => {
                  setEmail(acc.email);
                  setPassword(acc.pass);
                }}
                className="rounded-lg border border-slate-200 bg-slate-50 px-2 py-1.5 text-xs font-medium text-slate-700 hover:bg-indigo-50 hover:border-indigo-200 hover:text-indigo-700 transition cursor-pointer"
              >
                {acc.label}
              </button>
            ))}
          </div>
        </div>
      )}

      <div className="text-center text-xs text-slate-500">
        {mode === "login" ? (
          <button
            type="button"
            onClick={() => {
              setMode("register");
              setError(null);
            }}
            className="font-medium text-indigo-600 hover:text-indigo-700 cursor-pointer"
          >
            Нет аккаунта? Зарегистрироваться
          </button>
        ) : (
          <button
            type="button"
            onClick={() => {
              setMode("login");
              setError(null);
            }}
            className="font-medium text-indigo-600 hover:text-indigo-700 cursor-pointer"
          >
            Уже есть аккаунт? Войти
          </button>
        )}
      </div>
    </div>
  );
}
