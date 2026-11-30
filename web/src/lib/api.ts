import { z } from "zod";

// Public configuration only. NEVER import secret/service keys here (SEC-002).
export const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "/api/v1";

export const decisionSchema = z.object({
  decision_id: z.string(),
  effect: z.enum(["allow", "deny"]),
  reason_codes: z.array(z.string()),
  policy_version: z.string(),
  obligations: z
    .array(
      z.object({
        type: z.string(),
        fields: z.array(z.string()).optional(),
        filter: z.record(z.unknown()).optional(),
      })
    )
    .default([]),
});

export type Decision = z.infer<typeof decisionSchema>;

export interface AuthorizeInput {
  tenant_id: string;
  subject_id: string;
  action: string;
  resource: string;
  resource_id?: string;
  application?: string;
  relationships?: Record<string, unknown>;
  mfa?: boolean;
  step_up_fresh?: boolean;
}

export async function authorize(input: AuthorizeInput): Promise<Decision> {
  const res = await fetch(`${API_BASE}/authorize`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  if (!res.ok) {
    throw new Error(`authorization request failed (${res.status})`);
  }
  return decisionSchema.parse(await res.json());
}