-- name: CreateKnowledgeSource :one
INSERT INTO knowledge_sources (firm_id, client_id, document_id, kind, title)
VALUES (@firm_id, @client_id, @document_id, @kind, @title) RETURNING *;

-- name: DeleteKnowledgeForDocument :exec
DELETE FROM knowledge_sources WHERE document_id = @document_id;

-- name: InsertKnowledgeChunk :exec
INSERT INTO knowledge_chunks (source_id, firm_id, client_id, chunk_no, content, embedding, embedder)
VALUES (@source_id, @firm_id, @client_id, @chunk_no, @content, @embedding, @embedder);

-- name: ListKnowledgeSources :many
SELECT s.*, (SELECT count(*) FROM knowledge_chunks k WHERE k.source_id = s.id)::int AS chunk_count
FROM knowledge_sources s
WHERE s.firm_id = @firm_id
  AND ((sqlc.narg(client_id)::uuid IS NULL AND s.client_id IS NULL) OR s.client_id = sqlc.narg(client_id))
ORDER BY s.created_at DESC LIMIT 200;

-- name: DeleteKnowledgeSource :execrows
DELETE FROM knowledge_sources WHERE id = @id AND firm_id = @firm_id AND client_id IS NULL;

-- The client filter is part of the vector query itself, never applied afterwards.
-- With a client the search covers that client's chunks and firm-wide knowledge
-- (client_id IS NULL); without a client it covers firm-wide knowledge only.
-- name: SearchChunks :many
SELECT k.id, k.source_id, k.client_id, k.chunk_no, k.content, s.title, s.document_id, s.kind,
    (1 - (k.embedding <=> @query::vector))::real AS score
FROM knowledge_chunks k JOIN knowledge_sources s ON s.id = k.source_id
WHERE k.firm_id = @firm_id
  AND k.embedder = @embedder
  AND (k.client_id IS NULL OR k.client_id = sqlc.narg(client_id)::uuid)
ORDER BY k.embedding <=> @query::vector
LIMIT @lim;

-- name: CreateChatSession :one
INSERT INTO chat_sessions (firm_id, user_id, client_id, title) VALUES (@firm_id, @user_id, @client_id, @title) RETURNING *;

-- name: ListChatSessions :many
SELECT s.*, coalesce(c.name, '')::text AS client_name,
    (SELECT count(*) FROM chat_messages m WHERE m.session_id = s.id)::int AS message_count
FROM chat_sessions s LEFT JOIN clients c ON c.id = s.client_id
WHERE s.user_id = @user_id ORDER BY s.updated_at DESC LIMIT 100;

-- name: GetChatSession :one
SELECT * FROM chat_sessions WHERE id = @id AND user_id = @user_id;

-- name: TouchChatSession :exec
UPDATE chat_sessions SET updated_at = now() WHERE id = @id;

-- name: DeleteChatSession :execrows
DELETE FROM chat_sessions WHERE id = @id AND user_id = @user_id;

-- name: InsertChatMessage :one
INSERT INTO chat_messages (session_id, role, content, ai_generated) VALUES (@session_id, @role, @content, @ai_generated) RETURNING *;

-- name: ListChatMessages :many
SELECT * FROM chat_messages WHERE session_id = @session_id ORDER BY created_at;

-- name: InsertCitation :exec
INSERT INTO message_citations (message_id, chunk_id, rank, score) VALUES (@message_id, @chunk_id, @rank, @score);

-- name: ListCitationsForSession :many
SELECT mc.id, mc.message_id, mc.rank, mc.score, k.content, s.title, s.document_id, k.client_id
FROM message_citations mc
JOIN chat_messages m ON m.id = mc.message_id
JOIN knowledge_chunks k ON k.id = mc.chunk_id
JOIN knowledge_sources s ON s.id = k.source_id
WHERE m.session_id = @session_id ORDER BY m.created_at, mc.rank;

-- name: GetCitation :one
SELECT mc.id, mc.rank, mc.score, k.content, k.client_id, s.title, s.document_id, cs.user_id
FROM message_citations mc
JOIN chat_messages m ON m.id = mc.message_id
JOIN chat_sessions cs ON cs.id = m.session_id
JOIN knowledge_chunks k ON k.id = mc.chunk_id
JOIN knowledge_sources s ON s.id = k.source_id
WHERE mc.id = @id;

-- Full-text half of the hybrid search, with the same client filter as SearchChunks.
-- name: SearchChunksText :many
SELECT k.id, k.source_id, k.client_id, k.chunk_no, k.content, s.title, s.document_id, s.kind,
    ts_rank_cd(to_tsvector('german', translate(k.content, '-./', '   ')), to_tsquery('german', @query::text))::real AS score
FROM knowledge_chunks k JOIN knowledge_sources s ON s.id = k.source_id
WHERE k.firm_id = @firm_id
  AND (k.client_id IS NULL OR k.client_id = sqlc.narg(client_id)::uuid)
  AND to_tsvector('german', translate(k.content, '-./', '   ')) @@ to_tsquery('german', @query::text)
ORDER BY score DESC
LIMIT @lim;
