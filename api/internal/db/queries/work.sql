-- ───── Fristen ─────
-- name: ListDeadlineTemplates :many
SELECT * FROM deadline_templates WHERE firm_id = @firm_id ORDER BY name;

-- name: GetDeadlineTemplate :one
SELECT * FROM deadline_templates WHERE id = @id AND firm_id = @firm_id;

-- name: UpdateDeadlineTemplate :one
UPDATE deadline_templates SET name = @name, description = @description, lead_days = @lead_days
WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: ListDeadlines :many
SELECT dl.*, c.name AS client_name, c.client_no, coalesce(u.first_name || ' ' || u.last_name, '')::text AS assignee_name
FROM deadlines dl JOIN clients c ON c.id = dl.client_id LEFT JOIN users u ON u.id = dl.assignee_id
WHERE dl.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR dl.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = dl.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR dl.status = sqlc.narg(status))
  AND (sqlc.narg(due_from)::date IS NULL OR dl.due_on >= sqlc.narg(due_from))
  AND (sqlc.narg(due_to)::date IS NULL OR dl.due_on <= sqlc.narg(due_to))
ORDER BY dl.due_on, c.name
LIMIT @lim OFFSET @off;

-- name: CountDeadlines :one
SELECT count(*) FROM deadlines dl
WHERE dl.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR dl.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = dl.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR dl.status = sqlc.narg(status))
  AND (sqlc.narg(due_from)::date IS NULL OR dl.due_on >= sqlc.narg(due_from))
  AND (sqlc.narg(due_to)::date IS NULL OR dl.due_on <= sqlc.narg(due_to));

-- name: GetDeadline :one
SELECT * FROM deadlines WHERE id = @id AND firm_id = @firm_id;

-- name: CreateDeadline :one
INSERT INTO deadlines (firm_id, client_id, template_id, title, period_label, due_on, assignee_id)
VALUES (@firm_id, @client_id, @template_id, @title, @period_label, @due_on, @assignee_id)
RETURNING *;

-- name: DeadlineExists :one
SELECT EXISTS (SELECT 1 FROM deadlines WHERE client_id = @client_id AND template_id = @template_id AND period_label = @period_label);

-- name: UpdateDeadline :one
UPDATE deadlines SET status = @status, due_on = @due_on, assignee_id = @assignee_id,
    done_at = CASE WHEN @status::text = 'done' THEN coalesce(done_at, now()) ELSE NULL END
WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: DeadlinesDueForReminder :many
SELECT dl.*, c.name AS client_name FROM deadlines dl
JOIN clients c ON c.id = dl.client_id
LEFT JOIN deadline_templates t ON t.id = dl.template_id
WHERE dl.status = 'open' AND dl.assignee_id IS NOT NULL
  AND dl.due_on = current_date + coalesce(t.lead_days, 7);

-- name: MarkMissedDeadlines :execrows
UPDATE deadlines SET status = 'missed' WHERE status = 'open' AND due_on < current_date;

-- ───── Aufgaben ─────
-- name: ListTasks :many
SELECT t.*, coalesce(c.name, '')::text AS client_name, coalesce(u.first_name || ' ' || u.last_name, '')::text AS assignee_name
FROM tasks t LEFT JOIN clients c ON c.id = t.client_id LEFT JOIN users u ON u.id = t.assignee_id
WHERE t.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR t.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR t.assignee_id = sqlc.narg(restrict_user)
       OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = t.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(audience)::text IS NULL OR t.audience = sqlc.narg(audience))
  AND (sqlc.narg(assignee_id)::uuid IS NULL OR t.assignee_id = sqlc.narg(assignee_id))
ORDER BY CASE t.status WHEN 'in_progress' THEN 0 WHEN 'open' THEN 1 ELSE 2 END, t.due_on NULLS LAST, t.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountTasks :one
SELECT count(*) FROM tasks t
WHERE t.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR t.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR t.assignee_id = sqlc.narg(restrict_user)
       OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = t.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(audience)::text IS NULL OR t.audience = sqlc.narg(audience))
  AND (sqlc.narg(assignee_id)::uuid IS NULL OR t.assignee_id = sqlc.narg(assignee_id));

-- name: GetTask :one
SELECT * FROM tasks WHERE id = @id AND firm_id = @firm_id;

-- name: CreateTask :one
INSERT INTO tasks (firm_id, client_id, title, description, audience, status, priority, due_on, assignee_id, created_by, request_id)
VALUES (@firm_id, @client_id, @title, @description, @audience, 'open', @priority, @due_on, @assignee_id, @created_by, @request_id)
RETURNING *;

-- name: UpdateTask :one
UPDATE tasks SET title = @title, description = @description, status = @status, priority = @priority, due_on = @due_on,
    assignee_id = @assignee_id,
    completed_at = CASE WHEN @status::text = 'done' THEN coalesce(completed_at, now()) ELSE NULL END
WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: CompleteTasksForRequest :exec
UPDATE tasks SET status = 'done', completed_at = now() WHERE request_id = @request_id AND status <> 'done';

-- ───── Unterlagenanforderungen ─────
-- name: ListDocumentRequests :many
SELECT r.*, c.name AS client_name,
    (SELECT count(*) FROM document_request_items i WHERE i.request_id = r.id)::int AS item_count,
    (SELECT count(*) FROM document_request_items i WHERE i.request_id = r.id AND i.fulfilled_at IS NOT NULL)::int AS fulfilled_count
FROM document_requests r JOIN clients c ON c.id = r.client_id
WHERE r.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR r.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = r.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR r.status = sqlc.narg(status))
ORDER BY r.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountDocumentRequests :one
SELECT count(*) FROM document_requests r
WHERE r.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR r.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(restrict_user)::uuid IS NULL OR EXISTS (SELECT 1 FROM client_assignments a WHERE a.client_id = r.client_id AND a.user_id = sqlc.narg(restrict_user)))
  AND (sqlc.narg(status)::text IS NULL OR r.status = sqlc.narg(status));

-- name: GetDocumentRequest :one
SELECT r.*, c.name AS client_name FROM document_requests r JOIN clients c ON c.id = r.client_id
WHERE r.id = @id AND r.firm_id = @firm_id;

-- name: CreateDocumentRequest :one
INSERT INTO document_requests (firm_id, client_id, title, message, status, due_on, created_by)
VALUES (@firm_id, @client_id, @title, @message, @status, @due_on, @created_by) RETURNING *;

-- name: SetDocumentRequestStatus :exec
UPDATE document_requests SET status = @status,
    fulfilled_at = CASE WHEN @status::text = 'fulfilled' THEN now() ELSE fulfilled_at END
WHERE id = @id;

-- name: CreateDocumentRequestItem :one
INSERT INTO document_request_items (request_id, label, doc_type, period_label) VALUES (@request_id, @label, @doc_type, @period_label) RETURNING *;

-- name: ListDocumentRequestItems :many
SELECT * FROM document_request_items WHERE request_id = @request_id ORDER BY label;

-- name: GetDocumentRequestItem :one
SELECT i.*, r.client_id, r.firm_id FROM document_request_items i JOIN document_requests r ON r.id = i.request_id WHERE i.id = @id;

-- name: FulfillDocumentRequestItem :execrows
UPDATE document_request_items SET document_id = @document_id, fulfilled_at = now() WHERE id = @id AND fulfilled_at IS NULL;

-- name: CountOpenRequestItems :one
SELECT count(*) FROM document_request_items WHERE request_id = @request_id AND fulfilled_at IS NULL;
