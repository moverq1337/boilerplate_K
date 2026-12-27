export interface Contact {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  position: string;
  company_id?: string | null;
  company_name?: string;
  owner_id: string;
  owner_name?: string;
  notes: string;
  created_at: string;
  updated_at: string;
}

export interface ContactPayload {
  first_name: string;
  last_name?: string;
  email?: string;
  phone?: string;
  position?: string;
  company_id?: string | null;
  owner_id?: string | null;
  notes?: string;
}
