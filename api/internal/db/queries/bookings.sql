-- name: ListAccounts :many
SELECT * FROM accounts WHERE chart = @chart
  AND (sqlc.narg(q)::text IS NULL OR (number || ' ' || name) ILIKE '%' || sqlc.narg(q) || '%')
ORDER BY number;

-- name: GetAccount :one
SELECT * FROM accounts WHERE chart = @chart AND number = @number;

-- name: ListTaxKeys :many
SELECT * FROM tax_keys ORDER BY key;

-- name: GetTaxKey :one
SELECT * FROM tax_keys WHERE key = @key;

-- name: FindActiveRule :one
SELECT * FROM client_booking_rules
WHERE client_id = @client_id AND is_active
  AND ((match_field = 'supplier' AND lower(match_value) = lower(@supplier))
    OR (match_field = 'supplier_vat_id' AND @vat_id::text <> '' AND lower(match_value) = lower(@vat_id))
    OR (match_field = 'keyword' AND @text::text ILIKE '%' || match_value || '%'))
ORDER BY CASE match_field WHEN 'supplier_vat_id' THEN 0 WHEN 'supplier' THEN 1 ELSE 2 END, created_at DESC
LIMIT 1;

-- name: BumpRuleHit :exec
UPDATE client_booking_rules SET hit_count = hit_count + 1 WHERE id = @id;

-- name: UpsertBookingRule :one
INSERT INTO client_booking_rules (client_id, match_field, match_value, account_number, tax_key, created_by, created_from)
VALUES (@client_id, @match_field, @match_value, @account_number, @tax_key, @created_by, @created_from)
ON CONFLICT (client_id, match_field, lower(match_value)) WHERE is_active
DO UPDATE SET account_number = EXCLUDED.account_number, tax_key = EXCLUDED.tax_key,
    created_by = EXCLUDED.created_by, created_from = EXCLUDED.created_from, created_at = now()
RETURNING *;

-- name: SupersedeOpenSuggestions :exec
UPDATE booking_suggestions SET status = 'superseded' WHERE document_id = @document_id AND status = 'open';

-- name: CreateSuggestion :one
INSERT INTO booking_suggestions (document_id, client_id, account_number, contra_account, tax_key, amount_cents, booking_date,
    booking_text, confidence, source, rule_id, reasoning)
VALUES (@document_id, @client_id, @account_number, @contra_account, @tax_key, @amount_cents, @booking_date,
    @booking_text, @confidence, @source, @rule_id, @reasoning)
RETURNING *;

-- name: GetSuggestion :one
SELECT s.* FROM booking_suggestions s JOIN clients c ON c.id = s.client_id
WHERE s.id = @id AND c.firm_id = @firm_id;

-- name: GetOpenSuggestionForDocument :one
SELECT * FROM booking_suggestions WHERE document_id = @document_id AND status = 'open';

-- name: ListSuggestionsForDocument :many
SELECT * FROM booking_suggestions WHERE document_id = @document_id ORDER BY created_at DESC;

-- name: SetSuggestionStatus :execrows
UPDATE booking_suggestions SET status = @status WHERE id = @id AND status = 'open';

-- name: ReviewQueue :many
SELECT s.*, d.title AS document_title, d.mime_type, d.doc_type, d.created_at AS document_created_at,
    c.name AS client_name, c.client_no, c.chart,
    coalesce((SELECT value FROM extracted_fields f WHERE f.document_id = d.id AND f.field = 'supplier'), '')::text AS supplier,
    coalesce(a.name, '')::text AS account_name
FROM booking_suggestions s
JOIN documents d ON d.id = s.document_id
JOIN clients c ON c.id = s.client_id
LEFT JOIN accounts a ON a.chart = c.chart AND a.number = s.account_number
WHERE c.firm_id = @firm_id AND s.status = 'open'
  AND (sqlc.narg(client_id)::uuid IS NULL OR s.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = s.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(max_confidence)::real IS NULL OR s.confidence <= sqlc.narg(max_confidence))
ORDER BY
  CASE WHEN @sort::text = 'confidence' THEN s.confidence END ASC,
  s.created_at ASC
LIMIT @lim OFFSET @off;

-- name: CountReviewQueue :one
SELECT count(*) FROM booking_suggestions s JOIN clients c ON c.id = s.client_id
WHERE c.firm_id = @firm_id AND s.status = 'open'
  AND (sqlc.narg(client_id)::uuid IS NULL OR s.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = s.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(max_confidence)::real IS NULL OR s.confidence <= sqlc.narg(max_confidence));

-- name: InsertReviewDecision :one
INSERT INTO review_decisions (suggestion_id, decision, decided_by, old_account, new_account, old_tax_key, new_tax_key, comment, rule_created)
VALUES (@suggestion_id, @decision, @decided_by, @old_account, @new_account, @old_tax_key, @new_tax_key, @comment, @rule_created)
RETURNING *;

-- name: ListReviewDecisions :many
SELECT r.*, coalesce(u.first_name || ' ' || u.last_name, '')::text AS decided_by_name
FROM review_decisions r JOIN booking_suggestions s ON s.id = r.suggestion_id
LEFT JOIN users u ON u.id = r.decided_by
WHERE s.document_id = @document_id ORDER BY r.created_at DESC;

-- name: CreateBookingEntry :one
INSERT INTO booking_entries (firm_id, client_id, document_id, suggestion_id, account_number, contra_account, tax_key, amount_cents,
    debit_credit, booking_date, document_no, booking_text, approved_by, reversal_of)
VALUES (@firm_id, @client_id, @document_id, @suggestion_id, @account_number, @contra_account, @tax_key, @amount_cents,
    @debit_credit, @booking_date, @document_no, @booking_text, @approved_by, @reversal_of)
RETURNING *;

-- name: GetBookingEntry :one
SELECT * FROM booking_entries WHERE id = @id AND firm_id = @firm_id;

-- name: ListBookingEntries :many
SELECT b.*, coalesce(a.name, '')::text AS account_name, coalesce(u.first_name || ' ' || u.last_name, '')::text AS approved_by_name
FROM booking_entries b
JOIN clients c ON c.id = b.client_id
LEFT JOIN accounts a ON a.chart = c.chart AND a.number = b.account_number
LEFT JOIN users u ON u.id = b.approved_by
WHERE b.firm_id = @firm_id AND b.client_id = @client_id
  AND (sqlc.narg(date_from)::date IS NULL OR b.booking_date >= sqlc.narg(date_from))
  AND (sqlc.narg(date_to)::date IS NULL OR b.booking_date <= sqlc.narg(date_to))
  AND (sqlc.narg(account)::text IS NULL OR b.account_number = sqlc.narg(account))
  AND (sqlc.narg(exported)::bool IS NULL OR (b.export_id IS NOT NULL) = sqlc.narg(exported))
ORDER BY b.booking_date DESC, b.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountBookingEntries :one
SELECT count(*) FROM booking_entries b
WHERE b.firm_id = @firm_id AND b.client_id = @client_id
  AND (sqlc.narg(date_from)::date IS NULL OR b.booking_date >= sqlc.narg(date_from))
  AND (sqlc.narg(date_to)::date IS NULL OR b.booking_date <= sqlc.narg(date_to))
  AND (sqlc.narg(account)::text IS NULL OR b.account_number = sqlc.narg(account))
  AND (sqlc.narg(exported)::bool IS NULL OR (b.export_id IS NOT NULL) = sqlc.narg(exported));

-- name: AccountTotals :many
SELECT b.account_number, coalesce(a.name, '')::text AS account_name, count(*)::int AS entries, sum(b.amount_cents)::bigint AS total_cents
FROM booking_entries b JOIN clients c ON c.id = b.client_id
LEFT JOIN accounts a ON a.chart = c.chart AND a.number = b.account_number
WHERE b.client_id = @client_id AND b.booking_date BETWEEN @date_from AND @date_to
GROUP BY b.account_number, a.name ORDER BY total_cents DESC;

-- name: UnexportedEntriesForPeriod :many
SELECT * FROM booking_entries
WHERE client_id = @client_id AND export_id IS NULL AND booking_date BETWEEN @date_from AND @date_to
ORDER BY booking_date, created_at
FOR UPDATE;

-- name: EntriesForExport :many
SELECT * FROM booking_entries WHERE export_id = @export_id ORDER BY booking_date, created_at;

-- name: AttachEntriesToExport :exec
UPDATE booking_entries SET export_id = @export_id WHERE id = ANY(@ids::uuid[]) AND export_id IS NULL;

-- name: CreateDatevExport :one
INSERT INTO datev_exports (firm_id, client_id, period_from, period_to, entry_count, total_cents, sha256, storage_key, supersedes, created_by)
VALUES (@firm_id, @client_id, @period_from, @period_to, @entry_count, @total_cents, @sha256, @storage_key, @supersedes, @created_by)
RETURNING *;

-- name: InsertDatevExportLine :exec
INSERT INTO datev_export_lines (export_id, line_no, entry_id, csv_line) VALUES (@export_id, @line_no, @entry_id, @csv_line);

-- name: ListDatevExportLines :many
SELECT * FROM datev_export_lines WHERE export_id = @export_id ORDER BY line_no;

-- name: GetDatevExport :one
SELECT e.*, c.name AS client_name, c.client_no, coalesce(u.first_name || ' ' || u.last_name, '')::text AS created_by_name
FROM datev_exports e JOIN clients c ON c.id = e.client_id LEFT JOIN users u ON u.id = e.created_by
WHERE e.id = @id AND e.firm_id = @firm_id;

-- name: ListDatevExports :many
SELECT e.*, c.name AS client_name, c.client_no, coalesce(u.first_name || ' ' || u.last_name, '')::text AS created_by_name
FROM datev_exports e JOIN clients c ON c.id = e.client_id LEFT JOIN users u ON u.id = e.created_by
WHERE e.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR e.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = e.client_id AND ca.user_id = sqlc.narg(restrict_user)))
ORDER BY e.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountDatevExports :one
SELECT count(*) FROM datev_exports e
WHERE e.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR e.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = e.client_id AND ca.user_id = sqlc.narg(restrict_user)));

-- name: ExportDocumentIDs :many
SELECT DISTINCT b.document_id::uuid FROM booking_entries b WHERE b.export_id = @export_id AND b.document_id IS NOT NULL;
