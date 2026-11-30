// Official TypeScript SDK for the SSO platform.
// BACKEND/Node use only. NEVER bundle service credentials into browser code.

export interface AuthorizeInput {
  tenant_id: string;
  subject_id: string;
  action: string;
  resource: string;
  resource_id?: string;
  application?: string;
  attributes?: Record<string, unknown>;
  relationships?: Record<string, unknown>;
  mfa?: boolean;
  step_up_fresh?: boolean;
}

export interface Obligation {
  type: string;
  fields?: string[];
  filter?: Record<string, unknown>;
}

export interface Decision {
  decision_id: string;
  effect: "allow" | "deny";
  reason_codes: string[];
  obligations: Obligation[];
  policy_version: string;
}

export interface SDKConfig {
  baseURL: string;
  timeoutMs?: number;
  fetch?: typeof fetch;
}

export class SSOSDK {
  private baseURL: string;
  private timeoutMs: number;
  private fetchImpl: typeof fetch;

  constructor(cfg: SDKConfig) {
    this.baseURL = cfg.baseURL.replace(/\/$/, "");
    this.timeoutMs = cfg.timeoutMs ?? 10_000;
    this.fetchImpl = cfg.fetch ?? fetch;
  }

  // Authorize calls the authorization API. Fail-closed: any error returns a deny
  // decision so callers cannot accidentally allow on transport failure.
  async authorize(input: AuthorizeInput): Promise<Decision> {
    const deny = (reason: string): Decision => ({
      decision_id: "err_" + reason,
      effect: "deny",
      reason_codes: [reason],
      obligations: [],
      policy_version: "unknown",
    });
    try {
      const ctrl = new AbortController();
      const timer = setTimeout(() => ctrl.abort(), this.timeoutMs);
      const res = await this.fetchImpl(`${this.baseURL}/authorize`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
        signal: ctrl.signal,
      }).finally(() => clearTimeout(timer));
      if (!res.ok) return deny(`http_${res.status}`);
      const data = (await res.json()) as Decision;
      if (data.effect !== "allow" && data.effect !== "deny") return deny("invalid_response");
      return data;
    } catch {
      return deny("transport_error");
    }
  }
}