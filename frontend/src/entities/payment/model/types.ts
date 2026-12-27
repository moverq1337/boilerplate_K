export type PaymentStatus = "pending" | "waiting_for_capture" | "succeeded" | "canceled";

export interface Payment {
  id: string;
  deal_id?: string | null;
  deal_title?: string;
  contact_id?: string | null;
  contact_email?: string;
  provider: string;
  external_id: string;
  idempotence_key: string;
  amount: number;
  currency: string;
  status: PaymentStatus;
  confirmation_url?: string;
  description: string;
  paid_at?: string | null;
  created_by_id: string;
  created_at: string;
  updated_at: string;
}

export interface CreatePaymentPayload {
  deal_id?: string | null;
  contact_id?: string | null;
  amount: number;
  currency?: string;
  description?: string;
}
