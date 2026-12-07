-- Hybrid retrieval: German full-text search next to the vector index.
-- The expression must match SearchChunksText exactly so the index is used.
CREATE INDEX IF NOT EXISTS knowledge_chunks_fts ON knowledge_chunks USING gin (to_tsvector('german', content));
