"""Internal AI service. Only the Go API talks to it (Bearer INTERNAL_TOKEN);
it is never exposed through the reverse proxy."""

from __future__ import annotations

import hmac
import logging
from contextlib import asynccontextmanager
from typing import Annotated

from fastapi import Depends, FastAPI, Header, HTTPException
from pydantic import BaseModel, Field

from .config import Settings, get_settings
from .embedding import EMBEDDER, embed
from .providers import Chunk, Router
from .worker import Worker

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s %(message)s")
# httpx logs every worker poll at INFO.
logging.getLogger("httpx").setLevel(logging.WARNING)

state: dict = {}


@asynccontextmanager
async def lifespan(app: FastAPI):
    settings = get_settings()
    state["router"] = Router(settings)
    if settings.worker_enabled and settings.internal_token.get_secret_value():
        w = Worker(settings, state["router"])
        w.start()
        state["worker"] = w
    yield
    if "worker" in state:
        state["worker"].stop.set()


app = FastAPI(
    title="KanzleiPilot AI", version="1.0.0", lifespan=lifespan, docs_url=None, redoc_url=None, openapi_url=None
)


def auth(settings: Annotated[Settings, Depends(get_settings)], authorization: Annotated[str, Header()] = "") -> None:
    token = settings.internal_token.get_secret_value()
    if not token or not hmac.compare_digest(authorization.encode(), f"Bearer {token}".encode()):
        raise HTTPException(status_code=401, detail="unauthenticated")


def router() -> Router:
    if "router" not in state:
        state["router"] = Router(get_settings())
    return state["router"]


class EmbedIn(BaseModel):
    texts: list[Annotated[str, Field(max_length=20_000)]] = Field(max_length=64)


class AnswerChunkIn(BaseModel):
    ref: int
    title: str = Field("", max_length=300)
    content: str = Field(max_length=8000)


class AnswerIn(BaseModel):
    question: str = Field(min_length=1, max_length=2000)
    client_name: str = Field("", max_length=200)
    chunks: list[AnswerChunkIn] = Field(max_length=12)
    allow_llm: bool = False


class DraftIn(BaseModel):
    kind: str = Field(max_length=40)
    subject: str = Field(max_length=300)
    body: str = Field(max_length=20_000)
    facts: dict[str, str] = Field(default_factory=dict)
    allow_llm: bool = False


@app.get("/health")
def health() -> dict:
    w = state.get("worker")
    r = state.get("router")
    return {
        "status": "ok",
        "llm": "openai" if r and r.paid else "mock",
        "worker": {"processed": w.processed, "failed": w.failed} if w else None,
    }


@app.post("/v1/embed", dependencies=[Depends(auth)])
def embed_texts(body: EmbedIn) -> dict:
    return {"embedder": EMBEDDER, "vectors": [embed(t) for t in body.texts]}


@app.post("/v1/answer", dependencies=[Depends(auth)])
def answer(body: AnswerIn) -> dict:
    r = router()
    p = r.pick(body.allow_llm)
    chunks = [Chunk(c.ref, c.title, c.content) for c in body.chunks]
    try:
        out = p.answer(body.question, body.client_name, chunks)
    except Exception:
        # Paid provider failed: fall back to the extractive answer, never to an error.
        out = r.mock.answer(body.question, body.client_name, chunks)
    r.record(out.usage)
    return {"answer": out.answer, "used": out.used, "usage": out.usage.as_dict() if out.usage else None}


@app.post("/v1/draft", dependencies=[Depends(auth)])
def draft(body: DraftIn) -> dict:
    r = router()
    p = r.pick(body.allow_llm)
    try:
        out = p.draft(body.kind, body.subject, body.body, body.facts)
    except Exception:
        out = r.mock.draft(body.kind, body.subject, body.body, body.facts)
    r.record(out.usage)
    return {"subject": out.subject, "body": out.body, "usage": out.usage.as_dict() if out.usage else None}
