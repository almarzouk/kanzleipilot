"""Background worker: claims extraction jobs from the Go API and posts results."""

from __future__ import annotations

import contextlib
import logging
import threading

import httpx

from .config import Settings
from .pipeline import process
from .providers import Router

log = logging.getLogger("kanzleipilot.worker")

MAX_FILE_BYTES = 25 << 20


class Worker:
    def __init__(self, settings: Settings, router: Router, client: httpx.Client | None = None):
        self.settings = settings
        self.router = router
        self.http = client or httpx.Client(
            base_url=settings.api_base_url.rstrip("/") + "/internal/v1",
            headers={"Authorization": f"Bearer {settings.internal_token.get_secret_value()}"},
            timeout=30,
        )
        self.stop = threading.Event()
        self.processed = 0
        self.failed = 0

    def run_once(self) -> bool:
        """Claims and processes one job. Returns False when the queue is empty."""
        r = self.http.post("/jobs/claim", params={"worker": self.settings.worker_name})
        if r.status_code == 204:
            return False
        r.raise_for_status()
        job = r.json()
        job_id = job["job_id"]
        try:
            f = self.http.get(f"/jobs/{job_id}/file")
            f.raise_for_status()
            if len(f.content) > MAX_FILE_BYTES:
                raise ValueError("Datei zu groß")
            result = process(job, f.content, self.router)
            res = self.http.post(f"/jobs/{job_id}/result", json=result)
            res.raise_for_status()
            self.processed += 1
        except Exception as exc:
            self.failed += 1
            # Log the type only: messages may echo document content.
            log.warning("job failed", extra={"job_id": job_id, "error": type(exc).__name__})
            with contextlib.suppress(httpx.HTTPError):
                self.http.post(
                    f"/jobs/{job_id}/fail", json={"error": f"Verarbeitung fehlgeschlagen ({type(exc).__name__})"}
                )
        return True

    def loop(self) -> None:
        backoff = self.settings.worker_poll_seconds
        while not self.stop.is_set():
            try:
                busy = self.run_once()
                backoff = self.settings.worker_poll_seconds
            except httpx.HTTPError as exc:
                log.info("api not reachable: %s", type(exc).__name__)
                busy = False
                backoff = min(backoff * 2, 30)
            if not busy:
                self.stop.wait(backoff)

    def start(self) -> threading.Thread:
        t = threading.Thread(target=self.loop, name="worker", daemon=True)
        t.start()
        return t
