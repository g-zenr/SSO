"""Usage example for the SSO Python SDK (trusted backend only)."""
from sso_sdk import AuthorizeInput, SSOSDK


def main() -> None:
    sdk = SSOSDK(base_url="http://localhost:8080/api/v1", timeout=5.0)
    decision = sdk.authorize(
        AuthorizeInput(
            tenant_id="11111111-1111-1111-1111-111111111111",
            subject_id="user-1",
            action="document.read",
            resource="document",
            resource_id="doc-1",
            relationships={"assigned_user": "user-1"},
            mfa=True,
            step_up_fresh=True,
        )
    )
    if decision.allowed:
        print("allowed", decision.decision_id)
    else:
        print("denied", decision.reason_codes)


if __name__ == "__main__":
    main()