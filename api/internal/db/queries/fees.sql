-- ───── Zeiterfassung ─────
-- name: ListTimeEntries :many
SELECT t.*, c.name AS client_name, coalesce(u.first_name || ' ' || u.last_name, '')::text AS user_name
FROM time_entries t JOIN clients c ON c.id = t.client_id JOIN users u ON u.id = t.user_id
WHERE t.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR t.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(user_id)::uuid IS NULL OR t.user_id = sqlc.narg(user_id))
  AND (sqlc.narg(date_from)::date IS NULL OR t.work_date >= sqlc.narg(date_from))
  AND (sqlc.narg(date_to)::date IS NULL OR t.work_date <= sqlc.narg(date_to))
  AND (sqlc.narg(unbilled)::bool IS NULL OR (t.invoice_id IS NULL) = sqlc.narg(unbilled))
ORDER BY t.work_date DESC, t.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountTimeEntries :one
SELECT count(*), coalesce(sum(t.minutes), 0)::int AS minutes FROM time_entries t
WHERE t.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR t.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(user_id)::uuid IS NULL OR t.user_id = sqlc.narg(user_id))
  AND (sqlc.narg(date_from)::date IS NULL OR t.work_date >= sqlc.narg(date_from))
  AND (sqlc.narg(date_to)::date IS NULL OR t.work_date <= sqlc.narg(date_to))
  AND (sqlc.narg(unbilled)::bool IS NULL OR (t.invoice_id IS NULL) = sqlc.narg(unbilled));

-- name: CreateTimeEntry :one
INSERT INTO time_entries (firm_id, client_id, user_id, work_date, minutes, activity, billable)
VALUES (@firm_id, @client_id, @user_id, @work_date, @minutes, @activity, @billable) RETURNING *;

-- name: GetTimeEntry :one
SELECT * FROM time_entries WHERE id = @id AND firm_id = @firm_id;

-- name: DeleteTimeEntry :execrows
DELETE FROM time_entries WHERE id = @id AND firm_id = @firm_id AND invoice_id IS NULL;

-- name: UnbilledTimeForClient :many
SELECT * FROM time_entries WHERE client_id = @client_id AND invoice_id IS NULL AND billable
  AND work_date BETWEEN @date_from AND @date_to ORDER BY work_date FOR UPDATE;

-- name: AttachTimeToInvoice :exec
UPDATE time_entries SET invoice_id = @invoice_id WHERE id = ANY(@ids::uuid[]) AND invoice_id IS NULL;

-- name: DetachTimeFromInvoice :exec
UPDATE time_entries SET invoice_id = NULL WHERE invoice_id = @invoice_id;

-- ───── Honorarrechnungen ─────
-- name: NextFeeInvoiceNo :one
SELECT count(*)::int + 1 FROM fee_invoices WHERE firm_id = @firm_id AND extract(year FROM issued_on) = @year::int;

-- name: CreateFeeInvoice :one
INSERT INTO fee_invoices (firm_id, client_id, invoice_no, issued_on, due_on, net_cents, vat_cents, gross_cents, status, cancels, created_by)
VALUES (@firm_id, @client_id, @invoice_no, @issued_on, @due_on, @net_cents, @vat_cents, @gross_cents, @status, @cancels, @created_by)
RETURNING *;

-- name: InsertFeeInvoiceLine :exec
INSERT INTO fee_invoice_lines (invoice_id, position, description, quantity_milli, unit, unit_cents, total_cents)
VALUES (@invoice_id, @position, @description, @quantity_milli, @unit, @unit_cents, @total_cents);

-- name: ListFeeInvoiceLines :many
SELECT * FROM fee_invoice_lines WHERE invoice_id = @invoice_id ORDER BY position;

-- name: GetFeeInvoice :one
SELECT f.*, c.name AS client_name, c.client_no, c.street, c.zip, c.city
FROM fee_invoices f JOIN clients c ON c.id = f.client_id WHERE f.id = @id AND f.firm_id = @firm_id;

-- name: ListFeeInvoices :many
SELECT f.*, c.name AS client_name FROM fee_invoices f JOIN clients c ON c.id = f.client_id
WHERE f.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR f.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(status)::text IS NULL OR f.status = sqlc.narg(status))
ORDER BY f.issued_on DESC, f.invoice_no DESC
LIMIT @lim OFFSET @off;

-- name: CountFeeInvoices :one
SELECT count(*), coalesce(sum(gross_cents) FILTER (WHERE status = 'issued'), 0)::bigint AS outstanding_cents FROM fee_invoices f
WHERE f.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR f.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(status)::text IS NULL OR f.status = sqlc.narg(status));

-- Status changes are the only allowed update: amounts never change after issue.
-- name: SetFeeInvoiceStatus :one
UPDATE fee_invoices SET status = @status WHERE id = @id AND firm_id = @firm_id AND status = @from_status RETURNING *;

-- ───── KI-Protokoll & Kosten ─────
-- name: InsertAIAudit :one
INSERT INTO ai_audit_log (firm_id, client_id, kind, subject_type, subject_id, provider, model, summary, confidence, outcome)
VALUES (@firm_id, @client_id, @kind, @subject_type, @subject_id, @provider, @model, @summary, @confidence, @outcome)
RETURNING *;

-- name: DecideAIAudit :exec
UPDATE ai_audit_log SET outcome = @outcome, decided_by = @decided_by, decided_at = now()
WHERE subject_type = @subject_type AND subject_id = @subject_id AND outcome = 'pending';

-- name: ListAIAudit :many
SELECT l.*, coalesce(c.name, '')::text AS client_name, coalesce(u.first_name || ' ' || u.last_name, '')::text AS decided_by_name
FROM ai_audit_log l LEFT JOIN clients c ON c.id = l.client_id LEFT JOIN users u ON u.id = l.decided_by
WHERE l.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR l.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(kind)::text IS NULL OR l.kind = sqlc.narg(kind))
  AND (sqlc.narg(outcome)::text IS NULL OR l.outcome = sqlc.narg(outcome))
ORDER BY l.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountAIAudit :one
SELECT count(*) FROM ai_audit_log l
WHERE l.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR l.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(kind)::text IS NULL OR l.kind = sqlc.narg(kind))
  AND (sqlc.narg(outcome)::text IS NULL OR l.outcome = sqlc.narg(outcome));

-- name: AIQualityStats :many
SELECT kind, outcome, count(*)::int AS n, coalesce(avg(confidence), 0)::real AS avg_confidence
FROM ai_audit_log WHERE firm_id = @firm_id AND created_at >= @since GROUP BY kind, outcome ORDER BY kind, outcome;

-- name: InsertLLMUsage :exec
INSERT INTO llm_usage (firm_id, provider, model, operation, input_tokens, output_tokens, cost_microcents, latency_ms)
VALUES (@firm_id, @provider, @model, @operation, @input_tokens, @output_tokens, @cost_microcents, @latency_ms);

-- name: LLMCostToday :one
SELECT coalesce(sum(cost_microcents), 0)::bigint FROM llm_usage WHERE firm_id = @firm_id AND created_at >= date_trunc('day', now());

-- name: LLMUsageDaily :many
SELECT date_trunc('day', created_at)::date AS day, provider, model,
    count(*)::int AS calls, sum(input_tokens)::bigint AS input_tokens, sum(output_tokens)::bigint AS output_tokens,
    sum(cost_microcents)::bigint AS cost_microcents, avg(latency_ms)::int AS avg_latency_ms
FROM llm_usage WHERE firm_id = @firm_id AND created_at >= @since
GROUP BY 1, 2, 3 ORDER BY 1 DESC, 2, 3;

-- name: LLMUsageByOperation :many
SELECT operation, count(*)::int AS calls, sum(cost_microcents)::bigint AS cost_microcents
FROM llm_usage WHERE firm_id = @firm_id AND created_at >= @since GROUP BY operation ORDER BY cost_microcents DESC;

-- ───── Dashboard ─────
-- name: DashboardCounts :one
SELECT
    (SELECT count(*) FROM booking_suggestions s JOIN clients c ON c.id = s.client_id WHERE c.firm_id = @firm_id AND s.status = 'open'
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = s.client_id AND a.user_id = sqlc.narg(restrict_user))))::int AS open_reviews,
    (SELECT count(*) FROM documents d WHERE d.firm_id = @firm_id AND d.created_at >= date_trunc('day', now())
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = d.client_id AND a.user_id = sqlc.narg(restrict_user))))::int AS uploads_today,
    (SELECT count(*) FROM deadlines dl WHERE dl.firm_id = @firm_id AND dl.status = 'open' AND dl.due_on <= current_date + 7
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = dl.client_id AND a.user_id = sqlc.narg(restrict_user))))::int AS deadlines_week,
    (SELECT count(*) FROM tasks t WHERE t.firm_id = @firm_id AND t.status IN ('open','in_progress')
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR t.assignee_id = sqlc.narg(restrict_user)))::int AS open_tasks,
    (SELECT count(*) FROM assessments x WHERE x.firm_id = @firm_id AND x.status = 'to_check'
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = x.client_id AND a.user_id = sqlc.narg(restrict_user))))::int AS assessments_to_check,
    (SELECT count(*) FROM secure_messages m WHERE m.firm_id = @firm_id AND m.direction = 'from_client' AND m.read_at IS NULL
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = m.client_id AND a.user_id = sqlc.narg(restrict_user))))::int AS unread_messages,
    (SELECT count(*) FROM letter_drafts l WHERE l.firm_id = @firm_id AND l.status = 'draft'
        AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = l.client_id AND a.user_id = sqlc.narg(restrict_user))))::int AS drafts;

-- name: DocumentsPerDay :many
SELECT date_trunc('day', d.created_at)::date AS day, count(*)::int AS n
FROM documents d WHERE d.firm_id = @firm_id AND d.created_at >= current_date - 13
GROUP BY 1 ORDER BY 1;

-- ───── DSGVO ─────
-- name: CreateDSGVORequest :one
INSERT INTO dsgvo_requests (firm_id, client_id, user_id, kind, note) VALUES (@firm_id, @client_id, @user_id, @kind, @note) RETURNING *;

-- name: ListDSGVORequests :many
SELECT r.*, coalesce(c.name, '')::text AS client_name FROM dsgvo_requests r LEFT JOIN clients c ON c.id = r.client_id
WHERE r.firm_id = @firm_id ORDER BY r.created_at DESC LIMIT 200;

-- name: CompleteDSGVORequest :one
UPDATE dsgvo_requests SET status = @status, handled_by = @handled_by, completed_at = now(), note = @note
WHERE id = @id AND firm_id = @firm_id AND status = 'open' RETURNING *;

-- ───── Idempotency ─────
-- name: GetIdempotency :one
SELECT * FROM idempotency_keys WHERE user_id = @user_id AND key = @key AND created_at > now() - interval '24 hours';

-- name: PutIdempotency :exec
INSERT INTO idempotency_keys (key, user_id, response_status, response_body) VALUES (@key, @user_id, @response_status, @response_body)
ON CONFLICT DO NOTHING;
