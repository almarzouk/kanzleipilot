-- DSGVO Art. 15 (Auskunft) and Art. 17 (Löschung, eingeschränkt durch § 147 AO).

-- name: ExportClientDocuments :many
SELECT id, title, doc_type, status, source, mime_type, size_bytes, tax_year, retention_until, created_at
FROM documents WHERE client_id = @client_id ORDER BY created_at;

-- name: ExportClientBookings :many
SELECT id, booking_date, amount_cents, debit_credit, account_number, contra_account, tax_key, booking_text, created_at
FROM booking_entries WHERE client_id = @client_id ORDER BY booking_date;

-- name: ExportClientMessages :many
SELECT id, direction, subject, body, created_at, read_at FROM secure_messages WHERE client_id = @client_id ORDER BY created_at;

-- name: ExportClientFeeInvoices :many
SELECT id, invoice_no, issued_on, net_cents, vat_cents, gross_cents, status FROM fee_invoices WHERE client_id = @client_id ORDER BY issued_on;

-- name: ExportClientApprovals :many
SELECT id, title, status, created_at, decided_at, comment FROM client_approvals WHERE client_id = @client_id ORDER BY created_at;

-- name: AnonymizeClientUsers :many
UPDATE users u SET email = 'geloescht+' || u.id::text || '@invalid.example', first_name = 'Gelöscht', last_name = 'Gelöscht',
    phone = '', title = '', is_active = false, password_hash = '!', updated_at = now()
FROM client_users cu WHERE cu.user_id = u.id AND cu.client_id = @client_id
RETURNING u.id;

-- name: DeleteClientContacts :exec
DELETE FROM client_contacts WHERE client_id = @client_id;

-- name: DeleteClientChat :exec
DELETE FROM chat_sessions WHERE client_id = @client_id;

-- name: GetDSGVORequest :one
SELECT * FROM dsgvo_requests WHERE id = @id AND firm_id = @firm_id;

-- name: LatestBookingDate :one
SELECT coalesce(max(booking_date), '1900-01-01'::date)::date FROM booking_entries WHERE client_id = @client_id;
