import http from "k6/http";
import { check } from "k6";

// Local reference load for the authorization API. Never run against hosted
// free-tier infrastructure. Requires the API running locally (scripts/tasks.sh api).
export const options = {
  vus: 10,
  duration: "15s",
  thresholds: {
    http_req_duration: ["p(95)<100"], // authz API p95 target (ms)
    http_req_failed: ["rate<0.01"],
  },
};

const BASE = __ENV.BASE_URL || "http://localhost:8080/api/v1";

export default function () {
  const payload = JSON.stringify({
    tenant_id: "11111111-1111-1111-1111-111111111111",
    subject_id: "user-1",
    action: "document.read",
    resource: "document",
    resource_id: "doc-1",
    relationships: { assigned_user: "user-1" },
    mfa: true,
    step_up_fresh: true,
  });
  const res = http.post(`${BASE}/authorize`, payload, { headers: { "Content-Type": "application/json" } });
  check(res, { "status 200": (r) => r.status === 200 });
}