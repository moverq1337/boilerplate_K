import { describe, expect, it } from "vitest";
import { hasPermission } from "./rbac";

describe("RBAC permissions", () => {
  it("grants admin full permissions including users:write", () => {
    expect(hasPermission("admin", "users:write")).toBe(true);
    expect(hasPermission("admin", "deals:write")).toBe(true);
  });

  it("allows manager CRM mutations but blocks users:write", () => {
    expect(hasPermission("manager", "deals:write")).toBe(true);
    expect(hasPermission("manager", "companies:write")).toBe(true);
    expect(hasPermission("manager", "users:write")).toBe(false);
  });

  it("restricts viewer to read-only permissions", () => {
    expect(hasPermission("viewer", "deals:read")).toBe(true);
    expect(hasPermission("viewer", "analytics:read")).toBe(true);
    expect(hasPermission("viewer", "deals:write")).toBe(false);
    expect(hasPermission("viewer", "tasks:write")).toBe(false);
  });

  it("denies access for missing role", () => {
    expect(hasPermission(undefined, "deals:read")).toBe(false);
  });
});
