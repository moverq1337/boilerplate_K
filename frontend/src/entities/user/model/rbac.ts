import type { Permission, Role } from "./types";

const rolePermissions: Record<Role, Set<Permission>> = {
  admin: new Set<Permission>([
    "users:read",
    "users:write",
    "companies:read",
    "companies:write",
    "contacts:read",
    "contacts:write",
    "deals:read",
    "deals:write",
    "tasks:read",
    "tasks:write",
    "activities:read",
    "activities:write",
    "analytics:read",
    "payments:read",
    "payments:write",
  ]),
  manager: new Set<Permission>([
    "users:read",
    "companies:read",
    "companies:write",
    "contacts:read",
    "contacts:write",
    "deals:read",
    "deals:write",
    "tasks:read",
    "tasks:write",
    "activities:read",
    "activities:write",
    "analytics:read",
    "payments:read",
    "payments:write",
  ]),
  viewer: new Set<Permission>([
    "users:read",
    "companies:read",
    "contacts:read",
    "deals:read",
    "tasks:read",
    "activities:read",
    "analytics:read",
    "payments:read",
  ]),
};

export function hasPermission(role: Role | undefined | null, permission: Permission): boolean {
  if (!role) return false;
  return rolePermissions[role]?.has(permission) ?? false;
}

export const roleLabels: Record<Role, string> = {
  admin: "Администратор",
  manager: "Менеджер",
  viewer: "Наблюдатель",
};
