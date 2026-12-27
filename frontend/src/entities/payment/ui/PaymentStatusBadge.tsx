import { Badge } from "@/shared/ui/Badge";
import type { PaymentStatus } from "../model/types";

const statusMeta: Record<PaymentStatus, { label: string; tone: "amber" | "sky" | "emerald" | "rose" }> = {
  pending: { label: "Ожидает оплаты", tone: "amber" },
  waiting_for_capture: { label: "Ожидает подтверждения", tone: "sky" },
  succeeded: { label: "Оплачен", tone: "emerald" },
  canceled: { label: "Отменен", tone: "rose" },
};

export function PaymentStatusBadge({ status }: { status: PaymentStatus }) {
  const meta = statusMeta[status] ?? statusMeta.pending;
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}
