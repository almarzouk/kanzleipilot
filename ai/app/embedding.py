"""hashing-v1: deterministic feature-hashing embedder.

Must stay byte-for-byte compatible with api/internal/domain/embedding.go; a
shared test vector in both test suites guards this.
"""

import math
import unicodedata

EMBEDDER = "hashing-v1"
DIMS = 384

_UMLAUTS = str.maketrans({"ä": "ae", "ö": "oe", "ü": "ue", "ß": "ss"})


def _is_sep(ch: str) -> bool:
    # Mirrors Go: !unicode.IsLetter(r) && !unicode.IsDigit(r) (IsDigit = Nd).
    cat = unicodedata.category(ch)
    return not (cat.startswith("L") or cat == "Nd")


def tokenize(text: str) -> list[str]:
    s = text.lower().translate(_UMLAUTS)
    tokens: list[str] = []
    cur: list[str] = []
    for ch in s:
        if _is_sep(ch):
            if cur:
                tokens.append("".join(cur))
                cur = []
        else:
            cur.append(ch)
    if cur:
        tokens.append("".join(cur))
    # Go compares byte length (len(t) >= 2).
    return [t for t in tokens if len(t.encode()) >= 2]


def _fnv32a(data: bytes) -> int:
    h = 0x811C9DC5
    for b in data:
        h ^= b
        h = (h * 0x01000193) & 0xFFFFFFFF
    return h


def embed(text: str) -> list[float]:
    v = [0.0] * DIMS

    def add(feature: bytes, w: float) -> None:
        h = _fnv32a(feature)
        if h >> 31 == 1:
            w = -w
        v[h % DIMS] += w

    toks = tokenize(text)
    for i, t in enumerate(toks):
        raw = t.encode()
        add(b"t:" + raw, 1.0)
        if len(raw) > 5:
            # Go slices bytes (t[:5]), which may cut a multi-byte rune: hash raw bytes too.
            add(b"p:" + raw[:5], 0.5)
        if i > 0:
            add(b"b:" + toks[i - 1].encode() + b"_" + raw, 0.5)
    norm = math.sqrt(sum(x * x for x in v))
    if norm == 0:
        return v
    return [x / norm for x in v]


def chunk_text(text: str, max_words: int = 180, overlap: int = 30) -> list[str]:
    words = text.split()
    if not words:
        return []
    if max_words <= overlap:
        overlap = 0
    chunks: list[str] = []
    start = 0
    while True:
        end = min(start + max_words, len(words))
        chunks.append(" ".join(words[start:end]))
        if end == len(words):
            return chunks
        start += max_words - overlap
