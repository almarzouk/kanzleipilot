-- ───── Bescheide ─────
-- name: ListAssessments :many
SELECT a.*, c.name AS client_name, c.client_no,
    (SELECT count(*) FROM assessment_diffs d WHERE d.assessment_id = a.id AND d.severity <> 'info')::int AS diff_count
FROM assessments a JOIN clients c ON c.id = a.client_id
WHERE a.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR a.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = a.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status))
ORDER BY a.objection_due ASC
LIMIT @lim OFFSET @off;

-- name: CountAssessments :one
SELECT count(*) FROM assessments a
WHERE a.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR a.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = a.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status));

-- name: GetAssessment :one
SELECT a.*, c.name AS client_name, c.client_no FROM assessments a JOIN clients c ON c.id = a.client_id
WHERE a.id = @id AND a.firm_id = @firm_id;

-- name: CreateAssessment :one
INSERT INTO assessments (firm_id, client_id, document_id, tax_year, tax_type, issued_on, notified_on, objection_due, assessed, status)
VALUES (@firm_id, @client_id, @document_id, @tax_year, @tax_type, @issued_on, @notified_on, @objection_due, @assessed, @status)
RETURNING *;

-- name: SetAssessmentStatus :one
UPDATE assessments SET status = @status, checked_by = @checked_by WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: DeleteAssessmentDiffs :exec
DELETE FROM assessment_diffs WHERE assessment_id = @assessment_id;

-- name: InsertAssessmentDiff :exec
INSERT INTO assessment_diffs (assessment_id, field, label, declared_cents, assessed_cents, diff_cents, severity)
VALUES (@assessment_id, @field, @label, @declared_cents, @assessed_cents, @diff_cents, @severity);

-- name: ListAssessmentDiffs :many
SELECT * FROM assessment_diffs WHERE assessment_id = @assessment_id ORDER BY abs(diff_cents) DESC;

-- ───── Schreiben ─────
-- name: ListLetterTemplates :many
SELECT * FROM letter_templates WHERE firm_id = @firm_id ORDER BY name;

-- name: GetLetterTemplate :one
SELECT * FROM letter_templates WHERE firm_id = @firm_id AND (id = sqlc.narg(id)::uuid OR key = sqlc.narg(key)::text) LIMIT 1;

-- name: UpdateLetterTemplate :one
UPDATE letter_templates SET name = @name, subject = @subject, body = @body WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: ListLetterDrafts :many
SELECT l.*, c.name AS client_name, coalesce(u.first_name || ' ' || u.last_name, '')::text AS created_by_name
FROM letter_drafts l JOIN clients c ON c.id = l.client_id LEFT JOIN users u ON u.id = l.created_by
WHERE l.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR l.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = l.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR l.status = sqlc.narg(status))
  AND (sqlc.narg(kind)::text IS NULL OR l.kind = sqlc.narg(kind))
ORDER BY l.updated_at DESC
LIMIT @lim OFFSET @off;

-- name: CountLetterDrafts :one
SELECT count(*) FROM letter_drafts l
WHERE l.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR l.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = l.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR l.status = sqlc.narg(status))
  AND (sqlc.narg(kind)::text IS NULL OR l.kind = sqlc.narg(kind));

-- name: GetLetterDraft :one
SELECT l.*, c.name AS client_name FROM letter_drafts l JOIN clients c ON c.id = l.client_id
WHERE l.id = @id AND l.firm_id = @firm_id;

-- name: CreateLetterDraft :one
INSERT INTO letter_drafts (firm_id, client_id, template_id, assessment_id, request_id, kind, subject, body, ai_generated, created_by)
VALUES (@firm_id, @client_id, @template_id, @assessment_id, @request_id, @kind, @subject, @body, @ai_generated, @created_by)
RETURNING *;

-- name: UpdateLetterDraft :one
UPDATE letter_drafts SET subject = @subject, body = @body, updated_at = now()
WHERE id = @id AND firm_id = @firm_id AND status = 'draft' RETURNING *;

-- name: ApproveLetterDraft :one
UPDATE letter_drafts SET status = @status::text, approved_by = @approved_by, approved_at = now(),
    sent_at = CASE WHEN @status::text = 'sent' THEN now() END, updated_at = now()
WHERE id = @id AND firm_id = @firm_id AND status = 'draft' RETURNING *;

-- name: DiscardLetterDraft :execrows
UPDATE letter_drafts SET status = 'discarded', updated_at = now() WHERE id = @id AND firm_id = @firm_id AND status = 'draft';

-- ───── Sichere Nachrichten ─────
-- name: ListMessages :many
SELECT m.*, coalesce(u.first_name || ' ' || u.last_name, '')::text AS sender_name, c.name AS client_name
FROM secure_messages m JOIN clients c ON c.id = m.client_id LEFT JOIN users u ON u.id = m.sender_id
WHERE m.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR m.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = m.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(direction)::text IS NULL OR m.direction = sqlc.narg(direction))
ORDER BY m.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountMessages :one
SELECT count(*) FROM secure_messages m
WHERE m.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR m.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments ca WHERE ca.client_id = m.client_id AND ca.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(direction)::text IS NULL OR m.direction = sqlc.narg(direction));

-- name: GetMessage :one
SELECT * FROM secure_messages WHERE id = @id AND firm_id = @firm_id;

-- name: CreateMessage :one
INSERT INTO secure_messages (firm_id, client_id, sender_id, direction, subject, body, letter_id, document_id)
VALUES (@firm_id, @client_id, @sender_id, @direction, @subject, @body, @letter_id, @document_id) RETURNING *;

-- name: MarkMessageRead :exec
UPDATE secure_messages SET read_at = coalesce(read_at, now()) WHERE id = @id;

-- name: CountUnreadMessages :one
SELECT count(*) FROM secure_messages WHERE client_id = @client_id AND direction = @direction AND read_at IS NULL;

-- ───── Freigaben (Mandant) ─────
-- name: ListApprovals :many
SELECT a.*, c.name AS client_name FROM client_approvals a JOIN clients c ON c.id = a.client_id
WHERE a.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR a.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status))
ORDER BY a.created_at DESC LIMIT 200;

-- name: GetApproval :one
SELECT * FROM client_approvals WHERE id = @id AND firm_id = @firm_id;

-- name: CreateApproval :one
INSERT INTO client_approvals (firm_id, client_id, title, description, document_id, requested_by)
VALUES (@firm_id, @client_id, @title, @description, @document_id, @requested_by) RETURNING *;

-- name: DecideApproval :one
UPDATE client_approvals SET status = @status, decided_by = @decided_by, decided_at = now(), comment = @comment
WHERE id = @id AND client_id = @client_id AND status = 'pending' RETURNING *;
