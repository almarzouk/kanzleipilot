"""Turns a claimed job into the JobResult payload the Go API ingests."""

from __future__ import annotations

from .classify import suggest
from .embedding import EMBEDDER, chunk_text, embed
from .extract import extract
from .providers import Router

BOOKABLE = {"incoming_invoice", "outgoing_invoice", "receipt"}


def process(job: dict, data: bytes, router: Router) -> dict:
    ex = extract(data, job.get("mime_type", ""), job.get("client_name", ""))
    provider_name, model_name = "local", "extractor-v1"
    usage: list[dict] = []
    suggestion = None
    if ex.doc_type in BOOKABLE and ex.doc_type != "outgoing_invoice":
        text = " ".join([ex.get("supplier"), ex.get("description"), ex.text[:2000]])
        s = suggest(job.get("chart", "SKR03"), text, ex.get("vat_rate"))
        if s is None:
            provider = router.pick(bool(job.get("allow_llm")))
            if provider.name != "mock":
                s, u = provider.classify(job.get("chart", "SKR03"), ex.text)
                router.record(u)
                if u:
                    usage.append(u.as_dict())
                    provider_name, model_name = provider.name, provider.model
        if s is not None:
            s.booking_text = (ex.get("supplier") or "")[:60]
            suggestion = s.as_dict()
    chunks = []
    source = ex.text or " ".join(t for _, t in ex.pages)
    for part in chunk_text(source)[:40]:
        titled = f"{job.get('title', '')}: {part}"
        chunks.append({"content": part, "embedding": embed(titled)})
    return {
        "doc_type": ex.doc_type,
        "doc_type_confidence": ex.doc_type_confidence,
        "pages": [{"page_no": n, "text": t[:100_000], "confidence": None} for n, t in ex.pages],
        "fields": [f.__dict__ for f in ex.fields],
        "suggestion": suggestion,
        "assessment": ex.assessment,
        "chunks": chunks,
        "embedder": EMBEDDER,
        "provider": provider_name,
        "model": model_name,
        "usage": usage,
        "error": "",
    }
