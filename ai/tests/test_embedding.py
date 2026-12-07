from app.embedding import DIMS, chunk_text, embed, tokenize

# Shared test vector with api/internal/domain/embedding_test.go.
EXPECTED = {
    3: 0.218218,
    87: 0.218218,
    126: -0.436436,
    217: 0.436436,
    224: -0.218218,
    267: 0.218218,
    301: -0.436436,
    340: 0.436436,
    377: 0.218218,
}


def test_shared_vector_matches_go():
    v = embed("Aral Tankstelle Kraftstoff 2025")
    assert len(v) == DIMS
    nonzero = {i: round(x, 6) for i, x in enumerate(v) if abs(x) > 1e-9}
    assert nonzero == EXPECTED


def test_tokenize_folds_umlauts_and_drops_short_tokens():
    assert tokenize("Bürobedarf & Größe a 7 %") == ["buerobedarf", "groesse"]


def test_empty_text_is_zero_vector():
    assert all(x == 0 for x in embed("  - "))


def test_chunk_overlap():
    words = " ".join(str(i) for i in range(400))
    chunks = chunk_text(words, 180, 30)
    assert len(chunks) == 3
    assert chunks[1].split()[0] == "150"
