import { test, expect } from "@playwright/test";

// Real API E2E journeys against the running SSO API. These exercise actual
// endpoints (no mocks). Hosted Supabase is never targeted.

test("health and ping are live", async ({ request }) => {
  const h = await request.get("/healthz");
  expect(h.status()).toBe(200);
  const ping = await request.get("/api/v1/ping");
  expect(ping.status()).toBe(200);
});

test("tenant -> application -> authorize default-deny", async ({ request }) => {
  const tenantResp = await request.post("/api/v1/tenants", {
    headers: { "X-Tenant-Id": "t-e2e" },
    data: { slug: "e2e", name: "E2E" },
  });
  expect(tenantResp.status()).toBe(201);
  const tenant = await tenantResp.json();

  const appResp = await request.post("/api/v1/applications", {
    headers: { "X-Tenant-Id": tenant.id },
    data: { slug: "app-a", name: "App A", redirect_uris: ["https://app-a.example/cb"] },
  });
  expect(appResp.status()).toBe(201);

  // No matching attributes -> default deny.
  const dec = await request.post("/api/v1/authorize", {
    data: { tenant_id: tenant.id, subject_id: "u1", action: "document.read", resource: "document", resource_id: "d1" },
  });
  expect(dec.status()).toBe(200);
  expect((await dec.json()).effect).toBe("deny");
});

test("cross-tenant application access is denied (404)", async ({ request }) => {
  const t1 = await request.post("/api/v1/tenants", { headers: { "X-Tenant-Id": "t1" }, data: { slug: "a", name: "A" } });
  const app = await (await request.post("/api/v1/applications", { headers: { "X-Tenant-Id": "t1" }, data: { slug: "x", name: "X" } })).json();
  const cross = await request.get(`/api/v1/applications/${app.id}`, { headers: { "X-Tenant-Id": "t2" } });
  expect(cross.status()).toBe(404);
});

test("redirect URI allowlist rejects wildcard (SSO-002)", async ({ request }) => {
  const r = await request.post("/api/v1/applications", {
    headers: { "X-Tenant-Id": "t1" },
    data: { slug: "bad", name: "Bad", redirect_uris: ["https://*.evil.example/cb"] },
  });
  expect(r.status()).toBe(400);
});

test("self-escalation is denied (RBAC-002)", async ({ request }) => {
  await request.post("/api/v1/roles", { headers: { "X-Tenant-Id": "t1", "X-Profile-Id": "admin" }, data: { key: "r1", name: "R1" } });
  const roles = await (await request.get("/api/v1/roles", { headers: { "X-Tenant-Id": "t1" } })).json();
  const role = roles.items.find((x: any) => x.key === "r1");
  const assign = await request.post(`/api/v1/roles/${role.id}/assign`, {
    headers: { "X-Tenant-Id": "t1", "X-Profile-Id": "self" },
    data: { profile_id: "self", scope: "TENANT" },
  });
  expect(assign.status()).toBe(403);
});

test("unauthenticated tenant read is rejected (401)", async ({ request }) => {
  // GET tenant requires a caller profile (X-Profile-Id); without it -> 401.
  const r = await request.get("/api/v1/tenants/anything");
  expect(r.status()).toBe(401);
});