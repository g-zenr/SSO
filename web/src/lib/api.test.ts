import { describe, it, expect } from "vitest";
import { decisionSchema } from "./api";

describe("decisionSchema", () => {
  it("parses an allow decision", () => {
    const d = decisionSchema.parse({
      decision_id: "dec_1",
      effect: "allow",
      reason_codes: ["allowed", "assigned"],
      policy_version: "v1",
      obligations: [{ type: "field_mask", fields: ["salary"] }],
    });
    expect(d.effect).toBe("allow");
    expect(d.obligations[0].fields).toContain("salary");
  });

  it("rejects an invalid effect", () => {
    expect(() =>
      decisionSchema.parse({
        decision_id: "dec_1",
        effect: "maybe",
        reason_codes: [],
        policy_version: "v1",
      })
    ).toThrow();
  });
});