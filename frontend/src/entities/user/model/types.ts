export type Role = "admin" | "manager" | "viewer";

export type Permission =
  | "users:read"
  | "users:write"
  | "companies:read"
  | "companies:write"
  | "contacts:read"
  | "contacts:write"
  | "deals:read"
  | "deals:write"
  | "tasks:read"
  | "tasks:write"
  | "activities:read"
  | "activities:write"
  | "analytics:read"
  | "payments:read"
  | "payments:write";

export interface User {
  id: string;
  email: string;
  full_name: string;
  role: Role;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}
