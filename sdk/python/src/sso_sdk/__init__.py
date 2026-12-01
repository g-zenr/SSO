"""SSO Python SDK — trusted backend authorization client.

Fail-closed: any error yields a deny decision.
"""
from __future__ import annotations

import json
import urllib.error
import urllib.request
from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional

__all__ = ["AuthorizeInput", "Obligation", "Decision", "SSOSDK", "SDKError"]


class SDKError(Exception):
    """Raised for configuration errors (not for authorization failures)."""


@dataclass
class AuthorizeInput:
    tenant_id: str
    subject_id: str
    action: str
    resource: str
    resource_id: Optional[str] = None
    application: Optional[str] = None
    attributes: Dict[str, Any] = field(default_factory=dict)
    relationships: Dict[str, Any] = field(default_factory=dict)
    mfa: bool = False
    step_up_fresh: bool = False

    def to_dict(self) -> Dict[str, Any]:
        return {
            "tenant_id": self.tenant_id,
            "subject_id": self.subject_id,
            "action": self.action,
            "resource": self.resource,
            "resource_id": self.resource_id,
            "application": self.application,
            "attributes": self.attributes,
            "relationships": self.relationships,
            "mfa": self.mfa,
            "step_up_fresh": self.step_up_fresh,
        }


@dataclass
class Obligation:
    type: str
    fields: List[str] = field(default_factory=list)
    filter: Dict[str, Any] = field(default_factory=dict)


@dataclass
class Decision:
    decision_id: str
    effect: str
    reason_codes: List[str]
    obligations: List[Obligation]
    policy_version: str

    @property
    def allowed(self) -> bool:
        return self.effect == "allow"


def _deny(reason: str) -> Decision:
    return Decision(
        decision_id="err_" + reason,
        effect="deny",
        reason_codes=[reason],
        obligations=[],
        policy_version="unknown",
    )


class SSOSDK:
    def __init__(self, base_url: str, timeout: float = 10.0):
        if not base_url:
            raise SDKError("base_url is required")
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout

    def _post(self, path: str, payload: Dict[str, Any]) -> Decision:
        data = json.dumps(payload).encode("utf-8")
        req = urllib.request.Request(
            self.base_url + path,
            data=data,
            headers={"Content-Type": "application/json"},
            method="POST",
        )
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as resp:
                if resp.status != 200:
                    return _deny("http_%d" % resp.status)
                body = json.loads(resp.read().decode("utf-8"))
        except urllib.error.HTTPError as e:
            return _deny("http_%d" % e.code)
        except (urllib.error.URLError, TimeoutError, OSError):
            return _deny("transport_error")
        except (json.JSONDecodeError, ValueError):
            return _deny("parse_error")
        effect = body.get("effect")
        if effect not in ("allow", "deny"):
            return _deny("invalid_response")
        obligations = [
            Obligation(
                type=o.get("type", ""),
                fields=o.get("fields", []) or [],
                filter=o.get("filter", {}) or {},
            )
            for o in body.get("obligations", [])
        ]
        return Decision(
            decision_id=body.get("decision_id", ""),
            effect=effect,
            reason_codes=body.get("reason_codes", []) or [],
            obligations=obligations,
            policy_version=body.get("policy_version", "unknown"),
        )

    def authorize(self, inp: AuthorizeInput) -> Decision:
        return self._post("/authorize", inp.to_dict())

    def authorize_batch(self, inputs: List[AuthorizeInput]) -> List[Decision]:
        # Fail-closed per item; one failure never aborts the batch.
        return [self.authorize(i) for i in inputs]