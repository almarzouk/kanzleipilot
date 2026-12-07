-- Clients are always scoped by firm; @restrict_user limits the list to clients
-- assigned to that user (Sachbearbeitung sees assigned clients only).

-- name: ListClients :many
SELECT c.*,
    coalesce(r.first_name || ' ' || r.last_name, '')::text AS responsible_name,
    (SELECT count(*) FROM documents d WHERE d.client_id = c.id AND d.status = 'needs_review')::int AS open_reviews,
    coalesce((SELECT to_char(min(dl.due_on), 'YYYY-MM-DD') FROM deadlines dl WHERE dl.client_id = c.id AND dl.status = 'open'), '')::text AS next_deadline
FROM clients c LEFT JOIN users r ON r.id = c.responsible_id
WHERE c.firm_id = @firm_id
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = c.id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(q)::text IS NULL OR (c.name || ' ' || c.client_no::text || ' ' || c.city) ILIKE '%' || sqlc.narg(q) || '%')
  AND (sqlc.narg(status)::text IS NULL OR c.status = sqlc.narg(status))
  AND (sqlc.narg(legal_form)::text IS NULL OR c.legal_form = sqlc.narg(legal_form))
ORDER BY
  CASE WHEN @sort::text = 'client_no' THEN lpad(c.client_no::text, 10, '0') END,
  CASE WHEN @sort::text = 'reviews' THEN -(SELECT count(*) FROM documents d WHERE d.client_id = c.id AND d.status = 'needs_review') END,
  c.name
LIMIT @lim OFFSET @off;

-- name: CountClients :one
SELECT count(*) FROM clients c
WHERE c.firm_id = @firm_id
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = c.id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(q)::text IS NULL OR (c.name || ' ' || c.client_no::text || ' ' || c.city) ILIKE '%' || sqlc.narg(q) || '%')
  AND (sqlc.narg(status)::text IS NULL OR c.status = sqlc.narg(status))
  AND (sqlc.narg(legal_form)::text IS NULL OR c.legal_form = sqlc.narg(legal_form));

-- name: GetClient :one
SELECT c.*, coalesce(r.first_name || ' ' || r.last_name, '')::text AS responsible_name
FROM clients c LEFT JOIN users r ON r.id = c.responsible_id
WHERE c.id = @id AND c.firm_id = @firm_id;

-- name: GetClientFirm :one
SELECT firm_id FROM clients WHERE id = @id;

-- name: NextClientNo :one
SELECT coalesce(max(client_no), 10000)::int + 1 FROM clients WHERE firm_id = @firm_id;

-- name: CreateClient :one
INSERT INTO clients (firm_id, client_no, name, legal_form, industry, street, zip, city, email, phone, tax_number, vat_id, iban,
    chart, vat_period, permanent_extension, status, responsible_id, notes)
VALUES (@firm_id, @client_no, @name, @legal_form, @industry, @street, @zip, @city, @email, @phone, @tax_number, @vat_id, @iban,
    @chart, @vat_period, @permanent_extension, @status, @responsible_id, @notes)
RETURNING *;

-- name: UpdateClient :one
UPDATE clients SET name = @name, legal_form = @legal_form, industry = @industry, street = @street, zip = @zip, city = @city,
    email = @email, phone = @phone, tax_number = @tax_number, vat_id = @vat_id, iban = @iban, chart = @chart,
    vat_period = @vat_period, permanent_extension = @permanent_extension, status = @status, responsible_id = @responsible_id,
    notes = @notes, updated_at = now()
WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: AnonymizeClient :exec
UPDATE clients SET name = 'Gelöschter Mandant ' || client_no, street = '', zip = '', city = '', email = '', phone = '',
    iban = '', notes = '', status = 'terminated', anonymized_at = now(), updated_at = now()
WHERE id = @id AND firm_id = @firm_id;

-- name: ClientStats :one
SELECT
    (SELECT count(*) FROM documents d WHERE d.client_id = @client_id)::int AS documents,
    (SELECT count(*) FROM documents d WHERE d.client_id = @client_id AND d.status = 'needs_review')::int AS open_reviews,
    (SELECT count(*) FROM booking_entries b WHERE b.client_id = @client_id)::int AS bookings,
    (SELECT count(*) FROM booking_entries b WHERE b.client_id = @client_id AND b.export_id IS NULL)::int AS unexported,
    (SELECT count(*) FROM tasks t WHERE t.client_id = @client_id AND t.status IN ('open','in_progress'))::int AS open_tasks,
    (SELECT count(*) FROM deadlines dl WHERE dl.client_id = @client_id AND dl.status = 'open')::int AS open_deadlines,
    (SELECT coalesce(sum(minutes),0) FROM time_entries te WHERE te.client_id = @client_id AND te.invoice_id IS NULL AND te.billable)::int AS unbilled_minutes;

-- name: ListContacts :many
SELECT * FROM client_contacts WHERE client_id = @client_id ORDER BY name;

-- name: CreateContact :one
INSERT INTO client_contacts (client_id, name, function, email, phone) VALUES (@client_id, @name, @function, @email, @phone) RETURNING *;

-- name: DeleteContact :execrows
DELETE FROM client_contacts WHERE id = @id AND client_id = @client_id;

-- name: ListTaxYears :many
SELECT ty.*,
    (SELECT count(*) FROM documents d WHERE d.client_id = ty.client_id AND d.tax_year = ty.year)::int AS document_count
FROM tax_years ty WHERE ty.client_id = @client_id ORDER BY ty.year DESC;

-- name: GetTaxYear :one
SELECT * FROM tax_years WHERE client_id = @client_id AND year = @year;

-- name: UpsertTaxYear :one
INSERT INTO tax_years (client_id, year, status, declared, filed_at, notes)
VALUES (@client_id, @year, @status, @declared, @filed_at, @notes)
ON CONFLICT (client_id, year) DO UPDATE SET status = EXCLUDED.status, declared = EXCLUDED.declared,
    filed_at = EXCLUDED.filed_at, notes = EXCLUDED.notes
RETURNING *;

-- name: ListEngagements :many
SELECT * FROM engagements WHERE client_id = @client_id ORDER BY starts_on DESC;

-- name: CreateEngagement :one
INSERT INTO engagements (client_id, kind, starts_on, ends_on, monthly_fee_cents, notes)
VALUES (@client_id, @kind, @starts_on, @ends_on, @monthly_fee_cents, @notes) RETURNING *;

-- name: EndEngagement :execrows
UPDATE engagements SET ends_on = @ends_on WHERE id = @id AND client_id = @client_id;

-- name: ListClientUsers :many
SELECT u.id, u.email, u.first_name, u.last_name, u.is_active, u.last_login_at, u.is_demo
FROM client_users cu JOIN users u ON u.id = cu.user_id WHERE cu.client_id = @client_id;

-- name: LinkClientUser :exec
INSERT INTO client_users (client_id, user_id, is_primary) VALUES (@client_id, @user_id, @is_primary);

-- name: ListBookingRules :many
SELECT r.*, coalesce(u.first_name || ' ' || u.last_name, '')::text AS created_by_name
FROM client_booking_rules r LEFT JOIN users u ON u.id = r.created_by
WHERE r.client_id = @client_id ORDER BY r.is_active DESC, r.hit_count DESC, r.created_at DESC;

-- name: DeactivateBookingRule :execrows
UPDATE client_booking_rules SET is_active = false WHERE id = @id AND client_id = @client_id;
