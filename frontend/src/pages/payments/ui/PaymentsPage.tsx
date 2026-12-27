import { useState } from "react";
import { Check, Copy, CreditCard, ExternalLink, Mail, Plus, RefreshCw } from "lucide-react";
import { PaymentStatusBadge, usePaymentsQuery, type PaymentStatus } from "@/entities/payment";
import { useAuth } from "@/features/auth";
import { SendEmailModal } from "@/features/email-send";
import { PaymentFormModal, usePaymentMutations } from "@/features/payment-manage";
import { formatCurrency, formatDateTime } from "@/shared/lib/format";
import { Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { EmptyState } from "@/shared/ui/EmptyState";
import { PageLoader } from "@/shared/ui/Spinner";

export function PaymentsPage() {
  const { can } = useAuth();
  const canWritePayments = can("payments:write");
  const canSendEmail = can("activities:write");

  const [statusFilter, setStatusFilter] = useState<PaymentStatus | "all">("all");
  const [modalOpen, setModalOpen] = useState(false);
  const [emailOpen, setEmailOpen] = useState(false);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const { data, isLoading } = usePaymentsQuery({
    page_size: 100,
    status: statusFilter === "all" ? undefined : statusFilter,
  });
  const { syncPayment } = usePaymentMutations();

  const payments = data?.items ?? [];

  function copyLink(id: string, url: string) {
    void navigator.clipboard.writeText(url);
    setCopiedId(id);
    setTimeout(() => setCopiedId(null), 1500);
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Оплаты (ЮKassa)</h1>
          <p className="text-sm text-slate-500">
            Счета по сделкам, ссылки на оплату ЮKassa, webhook-статусы и чеки по SMTP
          </p>
        </div>
        <div className="flex items-center gap-2">
          {canSendEmail && (
            <Button variant="secondary" onClick={() => setEmailOpen(true)}>
              <Mail className="h-4 w-4" />
              Написать Email (SMTP)
            </Button>
          )}
          {canWritePayments && (
            <Button onClick={() => setModalOpen(true)}>
              <Plus className="h-4 w-4" />
              Выставить счет
            </Button>
          )}
        </div>
      </div>

      <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1 gap-1">
        {(
          [
            { id: "all", label: "Все" },
            { id: "pending", label: "Ожидают оплаты" },
            { id: "succeeded", label: "Оплачены" },
            { id: "canceled", label: "Отменены" },
          ] as const
        ).map((tab) => (
          <button
            key={tab.id}
            type="button"
            onClick={() => setStatusFilter(tab.id)}
            className={`rounded-lg px-3 py-1.5 text-xs font-medium cursor-pointer transition ${
              statusFilter === tab.id ? "bg-indigo-600 text-white" : "text-slate-600 hover:bg-slate-100"
            }`}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {isLoading ? (
        <PageLoader />
      ) : payments.length === 0 ? (
        <EmptyState
          title="Платежей пока нет"
          description="Выставьте первый счет через ЮKassa и привяжите его к сделке."
        />
      ) : (
        <Card className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-sm">
              <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-4 py-3">Платеж / Описание</th>
                  <th className="px-4 py-3">Сделка</th>
                  <th className="px-4 py-3">Сумма</th>
                  <th className="px-4 py-3">Статус</th>
                  <th className="px-4 py-3">Создан</th>
                  <th className="px-4 py-3 text-right">Действия</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 bg-white">
                {payments.map((p) => (
                  <tr key={p.id} className="hover:bg-slate-50/80">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-2 font-semibold text-slate-900">
                        <CreditCard className="h-4 w-4 text-indigo-500 shrink-0" />
                        <span>{p.description}</span>
                      </div>
                      <p className="mt-0.5 text-xs text-slate-400 font-mono">{p.external_id}</p>
                    </td>
                    <td className="px-4 py-3 text-slate-600">{p.deal_title || "-"}</td>
                    <td className="px-4 py-3 font-semibold text-slate-900">
                      {formatCurrency(p.amount, p.currency)}
                    </td>
                    <td className="px-4 py-3">
                      <PaymentStatusBadge status={p.status} />
                    </td>
                    <td className="px-4 py-3 text-xs text-slate-500">
                      {formatDateTime(p.created_at)}
                    </td>
                    <td className="px-4 py-3 text-right">
                      <div className="inline-flex items-center gap-1.5">
                        {p.confirmation_url && (
                          <>
                            <button
                              type="button"
                              onClick={() => copyLink(p.id, p.confirmation_url!)}
                              className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-indigo-600 cursor-pointer"
                              title="Скопировать ссылку на оплату"
                            >
                              {copiedId === p.id ? (
                                <Check className="h-4 w-4 text-emerald-600" />
                              ) : (
                                <Copy className="h-4 w-4" />
                              )}
                            </button>
                            <a
                              href={p.confirmation_url}
                              target="_blank"
                              rel="noreferrer"
                              className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-indigo-600"
                              title="Открыть страницу оплаты ЮKassa"
                            >
                              <ExternalLink className="h-4 w-4" />
                            </a>
                          </>
                        )}
                        {canWritePayments && p.status === "pending" && (
                          <Button
                            size="sm"
                            variant="secondary"
                            loading={syncPayment.isPending}
                            onClick={() => syncPayment.mutate({ id: p.id, status: "succeeded" })}
                          >
                            <RefreshCw className="h-3.5 w-3.5" />
                            Синхронизировать
                          </Button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      )}

      <PaymentFormModal open={modalOpen} onClose={() => setModalOpen(false)} />
      <SendEmailModal open={emailOpen} onClose={() => setEmailOpen(false)} />
    </div>
  );
}
