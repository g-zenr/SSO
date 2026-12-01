# SSO Python SDK

Official Python SDK for the SSO platform. **Trusted backend use only** — never
embed service credentials in browser or client-side code.

## Install
```
pip install .
```

## Usage
```python
from sso_sdk import SSOSDK, AuthorizeInput

sdk = SSOSDK(base_url="http://localhost:8080/api/v1", timeout=5.0)
decision = sdk.authorize(AuthorizeInput(
    tenant_id="t1", subject_id="u1", action="document.read",
    resource="document", resource_id="d1",
    relationships={"assigned_user": "u1"}, mfa=True, step_up_fresh=True,
))
if decision.effect == "allow":
    ...
```

The client is **fail-closed**: any transport/HTTP/parse error returns a `deny`
decision so callers never accidentally allow on failure.

## Batch
```python
results = sdk.authorize_batch([input1, input2])
```

## Test
```
pip install -e ".[dev]"
pytest
```