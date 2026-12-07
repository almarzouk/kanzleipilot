-- name: PortalCounts :one
SELECT
    (SELECT count(*) FROM document_requests r WHERE r.client_id = @client_id AND r.status = 'open')::int AS open_requests,
    (SELECT count(*) FROM secure_messages m WHERE m.client_id = @client_id AND m.direction = 'to_client' AND m.read_at IS NULL)::int AS unread_messages,
    (SELECT count(*) FROM client_approvals a WHERE a.client_id = @client_id AND a.status = 'pending')::int AS pending_approvals,
    (SELECT count(*) FROM documents d WHERE d.client_id = @client_id AND d.created_at >= date_trunc('year', now()))::int AS documents_this_year,
    (SELECT count(*) FROM documents d WHERE d.client_id = @client_id AND d.status IN ('uploaded','processing','needs_review'))::int AS documents_in_progress;

-- name: PortalUpcomingDeadlines :many
SELECT id, title, period_label, due_on FROM deadlines
WHERE client_id = @client_id AND status = 'open' AND due_on >= current_date
ORDER BY due_on LIMIT 5;

-- name: PortalOpenRequests :many
SELECT r.id, r.title, r.due_on,
    (SELECT count(*) FROM document_request_items i WHERE i.request_id = r.id AND i.fulfilled_at IS NULL)::int AS open_items
FROM document_requests r WHERE r.client_id = @client_id AND r.status = 'open'
ORDER BY r.due_on NULLS LAST LIMIT 10;

-- name: PortalOpenTasks :many
SELECT id, title, description, due_on, priority FROM tasks
WHERE client_id = @client_id AND audience = 'client' AND status IN ('open','in_progress')
ORDER BY due_on NULLS LAST, created_at LIMIT 20;
