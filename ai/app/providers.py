"""LLM providers behind one small interface.

MockProvider is deterministic and free; it runs in tests, CI and whenever the
budget is exhausted. OpenAIProvider is used only when LLM_PROVIDER=openai, a key
is configured, the Go API allows it for the request (firm budget) and the local
hard cap has room left.
"""

from __future__ import annotations

import json
import re
import threading
import time
from dataclasses import dataclass
from datetime import date
from typing import Protocol

from .classify import Suggestion, valid_account
from .config import Settings
from .embedding import tokenize


@dataclass
class Usage:
    provider: str
    model: str
    operation: str
    input_tokens: int = 0
    output_tokens: int = 0
    cost_microcents: int = 0
    latency_ms: int = 0

    def as_dict(self) -> dict:
        return self.__dict__.copy()


@dataclass
class Chunk:
    ref: int
    title: str
    content: str


@dataclass
class Answer:
    answer: str
    used: list[int]
    usage: Usage | None = None


@dataclass
class Draft:
    subject: str
    body: str
    usage: Usage | None = None


class Provider(Protocol):
    name: str
    model: str

    def answer(self, question: str, client_name: str, chunks: list[Chunk]) -> Answer: ...
    def draft(self, kind: str, subject: str, body: str, facts: dict[str, str]) -> Draft: ...
    def classify(self, chart: str, text: str) -> tuple[Suggestion | None, Usage | None]: ...


SYSTEM_PROMPT = (
    "Du bist der Assistent einer deutschen Steuerberatungskanzlei. Antworte sachlich auf Deutsch, "
    "ausschließlich auf Grundlage der nummerierten Quellen. Belege jede Aussage mit [n]. "
    "Wenn die Quellen die Frage nicht beantworten, sage das klar. Keine Steuerberatung für Dritte, "
    "keine erfundenen Paragraphen oder Beträge."
)


def _sentences(text: str) -> list[str]:
    return [s.strip() for s in re.split(r"(?<=[.!?])\s+", text) if len(s.strip()) > 20]


class MockProvider:
    name = "mock"
    model = "extractive-v1"

    def answer(self, question: str, client_name: str, chunks: list[Chunk]) -> Answer:
        q = set(tokenize(question))
        scored: list[tuple[int, int, str]] = []
        for c in chunks:
            for s in _sentences(c.content):
                overlap = len(q & set(tokenize(s)))
                if overlap:
                    scored.append((overlap, c.ref, s))
        scored.sort(key=lambda x: -x[0])
        if not scored:
            return Answer("Dazu finde ich in den vorhandenen Unterlagen keine belastbare Information.", [])
        parts, used = [], []
        for _, ref, s in scored[:3]:
            parts.append(f"{s} [{ref}]")
            if ref not in used:
                used.append(ref)
        return Answer(" ".join(parts), used)

    def draft(self, kind: str, subject: str, body: str, facts: dict[str, str]) -> Draft:
        text = body
        for k, v in facts.items():
            text = text.replace("{{" + k + "}}", v)
        return Draft(subject, text)

    def classify(self, chart: str, text: str) -> tuple[Suggestion | None, Usage | None]:
        return None, None


class Budget:
    """Process-local daily hard cap for paid calls (in cents)."""

    def __init__(self, cap_cents: int):
        self.cap_microcents = cap_cents * 1_000_000
        self.day = date.today()
        self.spent = 0
        self.lock = threading.Lock()

    def allows(self) -> bool:
        with self.lock:
            if date.today() != self.day:
                self.day, self.spent = date.today(), 0
            return self.spent < self.cap_microcents

    def add(self, microcents: int) -> None:
        with self.lock:
            self.spent += microcents


class OpenAIProvider:
    name = "openai"

    def __init__(self, settings: Settings):
        from openai import OpenAI

        self.client = OpenAI(api_key=settings.openai_api_key.get_secret_value(), timeout=45, max_retries=1)
        self.model = settings.openai_model
        self.price_in = settings.openai_price_in
        self.price_out = settings.openai_price_out

    def _chat(
        self, operation: str, messages: list[dict], json_mode: bool = False, max_tokens: int = 900
    ) -> tuple[str, Usage]:
        start = time.monotonic()
        kwargs: dict = {"model": self.model, "messages": messages, "max_completion_tokens": max_tokens}
        if json_mode:
            kwargs["response_format"] = {"type": "json_object"}
        res = self.client.chat.completions.create(**kwargs)
        u = res.usage
        tin, tout = (u.prompt_tokens, u.completion_tokens) if u else (0, 0)
        # USD per million tokens → microcents (1 USD ≈ 100 cents, 1 cent = 1e6 microcents).
        cost = int((tin * self.price_in + tout * self.price_out) * 100)
        usage = Usage(self.name, self.model, operation, tin, tout, cost, int((time.monotonic() - start) * 1000))
        return (res.choices[0].message.content or "").strip(), usage

    def answer(self, question: str, client_name: str, chunks: list[Chunk]) -> Answer:
        sources = "\n\n".join(f"[{c.ref}] {c.title}\n{c.content}" for c in chunks)
        who = f"Mandant: {client_name}\n" if client_name else ""
        text, usage = self._chat(
            "answer",
            [
                {"role": "system", "content": SYSTEM_PROMPT},
                {"role": "user", "content": f"{who}Quellen:\n{sources}\n\nFrage: {question}"},
            ],
        )
        refs = {c.ref for c in chunks}
        used = sorted({int(n) for n in re.findall(r"\[(\d+)\]", text) if int(n) in refs})
        return Answer(text, used, usage)

    def draft(self, kind: str, subject: str, body: str, facts: dict[str, str]) -> Draft:
        prompt = (
            "Überarbeite den folgenden Entwurf eines Kanzleischreibens sprachlich (förmliches Deutsch, Sie-Form). "
            "Ändere keine Beträge, Daten, Fristen oder Namen und erfinde keine neuen Tatsachen. "
            'Gib JSON {"subject": ..., "body": ...} zurück.\n\n'
            f"Art: {kind}\nFakten: {json.dumps(facts, ensure_ascii=False)}\nBetreff: {subject}\n\n{body}"
        )
        text, usage = self._chat("draft", [{"role": "user", "content": prompt}], json_mode=True, max_tokens=1500)
        try:
            data = json.loads(text)
            return Draft(str(data.get("subject") or subject)[:200], str(data.get("body") or body), usage)
        except (ValueError, AttributeError):
            return Draft(subject, body, usage)

    def classify(self, chart: str, text: str) -> tuple[Suggestion | None, Usage | None]:
        prompt = (
            f"Kontenrahmen {chart}. Schlage für diesen Eingangsbeleg ein Aufwandskonto und einen DATEV-Steuerschlüssel "
            "(9 = 19 % VSt, 8 = 7 % VSt, 0 = ohne) vor. "
            'Antworte als JSON {"account","tax_key","confidence","reasoning"}.\n\n' + text[:3000]
        )
        out, usage = self._chat("classify", [{"role": "user", "content": prompt}], json_mode=True, max_tokens=300)
        try:
            data = json.loads(out)
            acc, key = str(data.get("account", "")), str(data.get("tax_key", ""))
            if not valid_account(chart, acc) or key not in ("0", "8", "9"):
                return None, usage
            conf = min(max(float(data.get("confidence", 0.6)), 0.0), 0.9)
            return Suggestion(acc, key, conf, str(data.get("reasoning", ""))[:400]), usage
        except (ValueError, TypeError, AttributeError):
            return None, usage


class Router:
    """Chooses the paid provider only when everything allows it."""

    def __init__(self, settings: Settings):
        self.mock = MockProvider()
        self.budget = Budget(settings.llm_daily_budget_cents)
        self.paid: OpenAIProvider | None = None
        if settings.llm_provider == "openai" and settings.openai_api_key.get_secret_value():
            self.paid = OpenAIProvider(settings)

    def pick(self, allow_llm: bool) -> Provider:
        if allow_llm and self.paid is not None and self.budget.allows():
            return self.paid
        return self.mock

    def record(self, usage: Usage | None) -> None:
        if usage is not None:
            self.budget.add(usage.cost_microcents)
