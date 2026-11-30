import { describe, it, expect, vi } from "vitest";
import { SSOSDK } from "./index";

describe("SSOSDK", () => {
  it("returns allow on success", async () => {
    const fetchMock = vi.fn(async () =>
      new Response(JSON.stringify({ decision_id: "d1", effect: "allow", reason_codes: ["ok"], obligations: [], policy_version: "v1" }), { status: 200 })
    );
    const sdk = new SSOSDK({ baseURL: "http://api", fetch: fetchMock as unknown as typeof fetch });
    const d = await sdk.authorize({ tenant_id: "t", subject_id: "u", action: "a", resource: "r" });
    expect(d.effect).toBe("allow");
  });

  it("fails closed on transport error", async () => {
    const fetchMock = vi.fn(async () => { throw new Error("boom"); });
    const sdk = new SSOSDK({ baseURL: "http://api", fetch: fetchMock as unknown as typeof fetch });
    const d = await sdk.authorize({ tenant_id: "t", subject_id: "u", action: "a", resource: "r" });
    expect(d.effect).toBe("deny");
    expect(d.reason_codes).toContain("transport_error");
  });

  it("fails closed on http error", async () => {
    const fetchMock = vi.fn(async () => new Response("err", { status: 500 }));
    const sdk = new SSOSDK({ baseURL: "http://api", fetch: fetchMock as unknown as typeof fetch });
    const d = await sdk.authorize({ tenant_id: "t", subject_id: "u", action: "a", resource: "r" });
    expect(d.effect).toBe("deny");
  });
});