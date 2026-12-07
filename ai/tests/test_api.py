from typing import Any

import httpx
import pytest
from fastapi.testclient import TestClient
from pydantic import SecretStr

from app import main
from app.config import Settings, get_settings
from app.pipeline import process
from app.providers import Budget, Router
from app.worker import Worker

TOKEN = "test-internal-token-0123456789"


@pytest.fixture
def client(monkeypatch):
    settings = Settings(internal_token=SecretStr(TOKEN), llm_provider="mock", worker_enabled=False)
    main.app.dependency_overrides[get_settings] = lambda: settings
    monkeypatch.setattr(main, "get_settings", lambda: settings)
    main.state.clear()
    with TestClient(main.app) as c:
        yield c
    main.app.dependency_overrides.clear()


def h():
    return {"Authorization": f"Bearer {TOKEN}"}


def test_requires_token(client):
    assert client.post("/v1/embed", json={"texts": ["x"]}).status_code == 401
    assert client.post("/v1/embed", json={"texts": ["x"]}, headers={"Authorization": "Bearer nope"}).status_code == 401
    assert client.get("/health").json()["llm"] == "mock"


def test_embed_and_answer(client):
    r = client.post("/v1/embed", json={"texts": ["Tankstelle"]}, headers=h())
    assert r.json()["embedder"] == "hashing-v1" and len(r.json()["vectors"][0]) == 384
    r = client.post(
        "/v1/answer",
        headers=h(),
        json={
            "question": "Wann ist die Umsatzsteuer-Voranmeldung fällig?",
            "chunks": [
                {
                    "ref": 1,
                    "title": "Handbuch",
                    "content": "Die Umsatzsteuer-Voranmeldung ist am 10. des Folgemonats fällig. Sonstiges steht woanders.",
                }
            ],
        },
    )
    body = r.json()
    assert body["used"] == [1] and "[1]" in body["answer"] and body["usage"] is None


def test_draft_fills_facts_only(client):
    r = client.post(
        "/v1/draft",
        headers=h(),
        json={
            "kind": "objection",
            "subject": "Einspruch",
            "body": "Frist: {{frist}}",
            "facts": {"frist": "14.11.2026"},
        },
    )
    assert r.json()["body"] == "Frist: 14.11.2026"


def test_budget_blocks_paid_provider():
    b = Budget(1)
    assert b.allows()
    b.add(1_000_000)
    assert not b.allows()
    r = Router(Settings(llm_provider="openai", openai_api_key=SecretStr("")))
    assert r.pick(True).name == "mock"  # no key → never paid


def test_worker_round_trip(tmp_path):
    from pathlib import Path

    pdf = (Path(__file__).parent / "fixtures" / "eingangsrechnung.pdf").read_bytes()
    posted: dict[str, Any] = {}

    def handler(req: httpx.Request) -> httpx.Response:
        assert req.headers["authorization"] == f"Bearer {TOKEN}"
        if req.url.path.endswith("/jobs/claim"):
            if posted:
                return httpx.Response(204)
            return httpx.Response(
                200,
                json={
                    "job_id": "j1",
                    "document_id": "d1",
                    "mime_type": "application/pdf",
                    "title": "Miete",
                    "chart": "SKR04",
                    "client_name": "Bäckerei Hoffmann GmbH",
                    "allow_llm": False,
                },
            )
        if req.url.path.endswith("/file"):
            return httpx.Response(200, content=pdf)
        if req.url.path.endswith("/result"):
            import json

            posted.update(json.loads(req.content))
            return httpx.Response(204)
        return httpx.Response(404)

    s = Settings(internal_token=SecretStr(TOKEN), worker_enabled=False)
    http = httpx.Client(
        base_url="http://api/internal/v1",
        headers={"Authorization": f"Bearer {TOKEN}"},
        transport=httpx.MockTransport(handler),
    )
    w = Worker(s, Router(s), http)
    assert w.run_once() is True
    assert w.run_once() is False
    assert posted["doc_type"] == "incoming_invoice"
    assert posted["suggestion"]["account"] == "6310"
    assert posted["chunks"] and len(posted["chunks"][0]["embedding"]) == 384
    assert set(posted) == {
        "doc_type",
        "doc_type_confidence",
        "pages",
        "fields",
        "suggestion",
        "assessment",
        "chunks",
        "embedder",
        "provider",
        "model",
        "usage",
        "error",
    }


def test_unknown_mime():
    out = process({"mime_type": "image/jpeg", "chart": "SKR03"}, b"\xff\xd8", Router(Settings()))
    assert out["doc_type"] == "unknown" and out["suggestion"] is None
