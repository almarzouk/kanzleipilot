-- The default parser keeps "RHE-2610-9305" as a word plus signed numbers
-- ("-2610") and "14.10.2026" as one token, so invoice numbers and dates never
-- matched a plain query. Hyphens, dots and slashes become spaces before parsing.
-- The expression must match SearchChunksText exactly so the index is used.
DROP INDEX IF EXISTS knowledge_chunks_fts;
CREATE INDEX knowledge_chunks_fts ON knowledge_chunks USING gin (to_tsvector('german', translate(content, '-./', '   ')));
