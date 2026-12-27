export interface Company {
  id: string;
  name: string;
  industry: string;
  website: string;
  phone: string;
  address: string;
  notes: string;
  owner_id: string;
  owner_name?: string;
  contacts_count: number;
  deals_count: number;
  created_at: string;
  updated_at: string;
}

export interface CompanyPayload {
  name: string;
  industry?: string;
  website?: string;
  phone?: string;
  address?: string;
  notes?: string;
  owner_id?: string | null;
}
