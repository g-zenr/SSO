import json
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

import pytest

from sso_sdk import AuthorizeInput, Decision, SSOSDK, SDKError, Obligation


def make_input(**kw):
    base = dict(tenant_id="t1", subject_id="u1", action="document.read", resource="document", resource_id="d1")
    base.update(kw)
    return AuthorizeInput(**base)


class _Handler(BaseHTTPRequestHandler):
    response = {"decision_id": "d1", "effect": "allow", "reason_codes": ["ok"], "obligations": [], "policy_version": "v1"}
    status = 200
    last_body = None

    def do_POST(self):
        length = int(self.headers.get("Content-Length", 0))
        _Handler.last_body = json.loads(self.rfile.read(length))
        body = json.dumps(_Handler.response).encode()
        self.send_response(_Handler.status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *a):
        pass


@pytest.fixture
def server():
    srv = HTTPServer(("127.0.0.1", 0), _Handler)
    t = threading.Thread(target=srv.serve_forever, daemon=True)
    t.start()
    yield srv
    srv.shutdown()


def test_authorize_allow(server):
    _Handler.status = 200
    _Handler.response = {"decision_id": "d1", "effect": "allow", "reason_codes": ["ok"], "obligations": [{"type": "field_mask", "fields": ["salary"]}], "policy_version": "v1"}
    sdk = SSOSDK(base_url=f"http://127.0.0.1:{server.server_port}/api/v1")
    d = sdk.authorize(make_input())
    assert d.allowed
    assert d.obligations[0].fields == ["salary"]
    assert _Handler.last_body["tenant_id"] == "t1"


def test_authorize_http_error_denies(server):
    _Handler.status = 500
    sdk = SSOSDK(base_url=f"http://127.0.0.1:{server.server_port}/api/v1")
    d = sdk.authorize(make_input())
    assert not d.allowed
    assert "http_500" in d.reason_codes


def test_transport_error_fails_closed():
    sdk = SSOSDK(base_url="http://127.0.0.1:1/api/v1", timeout=0.5)
    d = sdk.authorize(make_input())
    assert not d.allowed


def test_batch():
    sdk = SSOSDK(base_url="http://127.0.0.1:1/api/v1", timeout=0.5)
    results = sdk.authorize_batch([make_input(), make_input(subject_id="u2")])
    assert len(results) == 2
    assert all(not r.allowed for r in results)


def test_requires_base_url():
    with pytest.raises(SDKError):
        SSOSDK(base_url="")


def test_invalid_response_denies(server):
    _Handler.status = 200
    _Handler.response = {"effect": "maybe"}
    sdk = SSOSDK(base_url=f"http://127.0.0.1:{server.server_port}/api/v1")
    d = sdk.authorize(make_input())
    assert not d.allowed