-- name: ListDocuments :many
SELECT d.*, c.name AS client_name, c.client_no,
    coalesce((SELECT value FROM extracted_fields f WHERE f.document_id = d.id AND f.field = 'supplier'), '')::text AS supplier,
    coalesce((SELECT value FROM extracted_fields f WHERE f.document_id = d.id AND f.field = 'gross_cents'), '')::text AS gross_cents,
    coalesce((SELECT value FROM extracted_fields f WHERE f.document_id = d.id AND f.field = 'invoice_date'), '')::text AS invoice_date
FROM documents d JOIN clients c ON c.id = d.client_id
WHERE d.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR d.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = d.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR d.status = sqlc.narg(status))
  AND (sqlc.narg(doc_type)::text IS NULL OR d.doc_type = sqlc.narg(doc_type))
  AND (sqlc.narg(tax_year)::int IS NULL OR d.tax_year = sqlc.narg(tax_year))
  AND (sqlc.narg(q)::text IS NULL OR d.title ILIKE '%' || sqlc.narg(q) || '%' OR c.name ILIKE '%' || sqlc.narg(q) || '%')
ORDER BY d.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountDocuments :one
SELECT count(*) FROM documents d JOIN clients c ON c.id = d.client_id
WHERE d.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR d.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = d.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR d.status = sqlc.narg(status))
  AND (sqlc.narg(doc_type)::text IS NULL OR d.doc_type = sqlc.narg(doc_type))
  AND (sqlc.narg(tax_year)::int IS NULL OR d.tax_year = sqlc.narg(tax_year))
  AND (sqlc.narg(q)::text IS NULL OR d.title ILIKE '%' || sqlc.narg(q) || '%' OR c.name ILIKE '%' || sqlc.narg(q) || '%');

-- name: DocumentStatusCounts :many
SELECT d.status, count(*)::int AS n FROM documents d
WHERE d.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR d.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = d.client_id AND a.user_id = sqlc.narg(restrict_user)))
GROUP BY d.status;

-- name: GetDocument :one
SELECT d.*, c.name AS client_name, c.client_no
FROM documents d JOIN clients c ON c.id = d.client_id
WHERE d.id = @id AND d.firm_id = @firm_id;

-- name: GetDocumentByID :one
SELECT * FROM documents WHERE id = @id;

-- name: FindDocumentBySha :one
SELECT id FROM documents WHERE client_id = @client_id AND sha256 = @sha256 AND status <> 'duplicate' ORDER BY created_at LIMIT 1;

-- name: CountUploadsToday :one
SELECT count(*) FROM documents WHERE firm_id = @firm_id AND created_at >= date_trunc('day', now());

-- name: CreateUploadBatch :one
INSERT INTO upload_batches (client_id, uploaded_by, channel, file_count) VALUES (@client_id, @uploaded_by, @channel, @file_count) RETURNING *;

-- name: CreateDocument :one
INSERT INTO documents (firm_id, client_id, batch_id, tax_year, title, doc_type, status, source, mime_type, size_bytes, sha256, storage_key, uploaded_by, retention_until)
VALUES (@firm_id, @client_id, @batch_id, @tax_year, @title, @doc_type, @status, @source, @mime_type, @size_bytes, @sha256, @storage_key, @uploaded_by, @retention_until)
RETURNING *;

-- name: InsertDocumentVersion :exec
INSERT INTO document_versions (document_id, version, storage_key, sha256, reason, created_by)
VALUES (@document_id, @version, @storage_key, @sha256, @reason, @created_by);

-- name: ListDocumentVersions :many
SELECT v.*, coalesce(u.first_name || ' ' || u.last_name, '')::text AS created_by_name
FROM document_versions v LEFT JOIN users u ON u.id = v.created_by
WHERE v.document_id = @document_id ORDER BY v.version;

-- name: SetDocumentStatus :exec
UPDATE documents SET status = @status, updated_at = now() WHERE id = @id;

-- name: SetDocumentMeta :one
UPDATE documents SET title = @title, doc_type = @doc_type, tax_year = @tax_year, updated_at = now()
WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: LockDocument :exec
UPDATE documents SET locked_at = now(), status = 'exported', updated_at = now() WHERE id = @id;

-- name: ListDocumentPages :many
SELECT * FROM document_pages WHERE document_id = @document_id ORDER BY page_no;

-- name: UpsertDocumentPage :exec
INSERT INTO document_pages (document_id, page_no, text_content, ocr_confidence) VALUES (@document_id, @page_no, @text_content, @ocr_confidence)
ON CONFLICT (document_id, page_no) DO UPDATE SET text_content = EXCLUDED.text_content, ocr_confidence = EXCLUDED.ocr_confidence;

-- name: ListExtractedFields :many
SELECT * FROM extracted_fields WHERE document_id = @document_id ORDER BY field;

-- name: UpsertExtractedField :exec
INSERT INTO extracted_fields (document_id, field, value, confidence, source, corrected_by)
VALUES (@document_id, @field, @value, @confidence, @source, @corrected_by)
ON CONFLICT (document_id, field) DO UPDATE SET value = EXCLUDED.value, confidence = EXCLUDED.confidence,
    source = EXCLUDED.source, corrected_by = EXCLUDED.corrected_by;

-- name: FindDuplicateByInvoiceNo :one
SELECT f.document_id FROM extracted_fields f JOIN documents d ON d.id = f.document_id
WHERE d.client_id = @client_id AND f.field = 'invoice_no' AND f.value = @invoice_no AND f.document_id <> @document_id
  AND EXISTS (SELECT 1 FROM extracted_fields s WHERE s.document_id = f.document_id AND s.field = 'supplier' AND lower(s.value) = lower(@supplier))
ORDER BY d.created_at LIMIT 1;

-- name: InsertDuplicateLink :exec
INSERT INTO duplicate_links (document_id, duplicate_of, reason) VALUES (@document_id, @duplicate_of, @reason) ON CONFLICT DO NOTHING;

-- name: ListDuplicates :many
SELECT l.*, d.title AS other_title, d.created_at AS other_created_at
FROM duplicate_links l JOIN documents d ON d.id = l.duplicate_of
WHERE l.document_id = @document_id;

-- name: ResolveDuplicate :execrows
UPDATE duplicate_links SET resolved = true WHERE document_id = @document_id;

-- name: EnqueueJob :one
INSERT INTO extraction_jobs (document_id, kind) VALUES (@document_id, @kind) RETURNING *;

-- name: GetJob :one
SELECT * FROM extraction_jobs WHERE id = @id;

-- name: ListJobsForDocument :many
SELECT * FROM extraction_jobs WHERE document_id = @document_id ORDER BY queued_at DESC;

-- name: FinishJob :exec
UPDATE extraction_jobs SET status = @status, error = @error, finished_at = now(), locked_until = NULL WHERE id = @id;

-- name: RequeueStaleJobs :execrows
UPDATE extraction_jobs SET status = 'queued', locked_until = NULL
WHERE status = 'running' AND locked_until < now() AND attempts < 3;

-- name: FailExhaustedJobs :many
UPDATE extraction_jobs SET status = 'failed', error = 'timeout after 3 attempts', finished_at = now()
WHERE status = 'running' AND locked_until < now() AND attempts >= 3
RETURNING document_id;

-- name: JobQueueStats :many
SELECT j.status, count(*)::int AS n FROM extraction_jobs j JOIN documents d ON d.id = j.document_id
WHERE d.firm_id = @firm_id AND j.queued_at > now() - interval '7 days' GROUP BY j.status;

-- name: ListUploadBatches :many
SELECT b.*, coalesce(u.first_name || ' ' || u.last_name, '')::text AS uploaded_by_name
FROM upload_batches b LEFT JOIN users u ON u.id = b.uploaded_by
WHERE b.client_id = @client_id ORDER BY b.created_at DESC LIMIT 50;

-- The worker claims one job at a time; SKIP LOCKED lets several workers run
-- side by side without taking the same job.
-- name: ClaimJob :one
-- Workers take the queue lock shared; the seeder holds it exclusively while it
-- rebuilds the data, so a live worker cannot grab jobs the seeder processes itself.
UPDATE extraction_jobs SET status = 'running', attempts = attempts + 1, worker = @worker,
    started_at = now(), locked_until = now() + interval '5 minutes'
WHERE pg_try_advisory_xact_lock_shared(7316001) AND id = (
    SELECT j.id FROM extraction_jobs j WHERE j.status = 'queued'
    ORDER BY j.queued_at FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING *;
