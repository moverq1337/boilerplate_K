export type DealStatus = "open" | "won" | "lost";

export interface PipelineStage {
  id: string;
  name: string;
  slug: string;
  position: number;
  color: string;
  probability: number;
  is_won: boolean;
  is_lost: boolean;
}

export interface Deal {
  id: string;
  title: string;
  amount: number;
  currency: string;
  stage_id: string;
  stage?: PipelineStage;
  status: DealStatus;
  probability: number;
  expected_close_date?: string | null;
  company_id?: string | null;
  company_name?: string;
  contact_id?: string | null;
  contact_name?: string;
  owner_id: string;
  owner_name?: string;
  position: number;
  description: string;
  created_at: string;
  updated_at: string;
}

export interface DealPayload {
  title: string;
  amount: number;
  currency?: string;
  stage_id?: string | null;
  probability?: number | null;
  expected_close_date?: string | null;
  company_id?: string | null;
  contact_id?: string | null;
  owner_id?: string | null;
  description?: string;
}
