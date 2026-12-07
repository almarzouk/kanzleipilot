-- name: GetFirm :one
SELECT * FROM firms WHERE id = @id;

-- name: UpdateFirm :one
UPDATE firms SET name = @name, street = @street, zip = @zip, city = @city, email = @email, phone = @phone,
    chamber = @chamber, vat_id = @vat_id, datev_consultant_no = @datev_consultant_no, default_chart = @default_chart
WHERE id = @id RETURNING *;

-- name: GetFirmSettings :one
SELECT * FROM firm_settings WHERE firm_id = @firm_id;

-- name: UpdateFirmSettings :one
UPDATE firm_settings SET llm_daily_budget_cents = @llm_daily_budget_cents, auto_processing_enabled = @auto_processing_enabled,
    daily_upload_limit = @daily_upload_limit, hourly_rate_cents = @hourly_rate_cents, updated_at = now()
WHERE firm_id = @firm_id RETURNING *;

-- name: ListStaff :many
SELECT u.*,
    (SELECT count(*) FROM client_assignments a WHERE a.user_id = u.id)::int AS client_count
FROM users u
WHERE u.firm_id = @firm_id AND u.role <> 'mandant'
  AND (sqlc.narg(role)::text IS NULL OR u.role = sqlc.narg(role))
  AND (sqlc.narg(q)::text IS NULL OR (u.first_name || ' ' || u.last_name || ' ' || u.email) ILIKE '%' || sqlc.narg(q) || '%')
ORDER BY u.last_name, u.first_name;

-- name: CreateUser :one
INSERT INTO users (firm_id, role, email, password_hash, first_name, last_name, title, phone, locale, is_demo)
VALUES (@firm_id, @role, @email, @password_hash, @first_name, @last_name, @title, @phone, @locale, @is_demo)
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET role = @role, first_name = @first_name, last_name = @last_name, title = @title, phone = @phone,
    is_active = @is_active, updated_at = now()
WHERE id = @id AND firm_id = @firm_id RETURNING *;

-- name: ListAssignmentsForClient :many
SELECT a.client_id, a.user_id, a.role, a.created_at, u.first_name, u.last_name, u.role AS user_role
FROM client_assignments a JOIN users u ON u.id = a.user_id
WHERE a.client_id = @client_id ORDER BY a.role, u.last_name;

-- name: ListAssignmentsForUser :many
SELECT a.client_id, a.role, c.name, c.client_no
FROM client_assignments a JOIN clients c ON c.id = a.client_id
WHERE a.user_id = @user_id ORDER BY c.name;

-- name: UpsertAssignment :exec
INSERT INTO client_assignments (client_id, user_id, role) VALUES (@client_id, @user_id, @role)
ON CONFLICT (client_id, user_id) DO UPDATE SET role = EXCLUDED.role;

-- name: DeleteAssignment :execrows
DELETE FROM client_assignments WHERE client_id = @client_id AND user_id = @user_id;

-- name: IsAssigned :one
SELECT EXISTS (SELECT 1 FROM client_assignments WHERE client_id = @client_id AND user_id = @user_id);

-- name: ListNotifications :many
SELECT * FROM notifications WHERE user_id = @user_id
ORDER BY created_at DESC LIMIT @lim;

-- name: CountUnreadNotifications :one
SELECT count(*) FROM notifications WHERE user_id = @user_id AND read_at IS NULL;

-- name: MarkNotificationRead :execrows
UPDATE notifications SET read_at = now() WHERE id = @id AND user_id = @user_id AND read_at IS NULL;

-- name: MarkAllNotificationsRead :exec
UPDATE notifications SET read_at = now() WHERE user_id = @user_id AND read_at IS NULL;

-- name: InsertNotification :exec
INSERT INTO notifications (user_id, kind, title, body, link) VALUES (@user_id, @kind, @title, @body, @link);

-- name: InsertAuditEvent :exec
INSERT INTO audit_events (firm_id, actor_id, action, entity_type, entity_id, client_id, details, ip)
VALUES (@firm_id, @actor_id, @action, @entity_type, @entity_id, @client_id, @details, @ip);

-- name: ListAuditEvents :many
SELECT e.*, coalesce(u.first_name || ' ' || u.last_name, 'System')::text AS actor_name
FROM audit_events e LEFT JOIN users u ON u.id = e.actor_id
WHERE e.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR e.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(entity_type)::text IS NULL OR e.entity_type = sqlc.narg(entity_type))
ORDER BY e.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountAuditEvents :one
SELECT count(*) FROM audit_events e
WHERE e.firm_id = @firm_id
  AND (sqlc.narg(client_id)::uuid IS NULL OR e.client_id = sqlc.narg(client_id))
  AND (sqlc.narg(entity_type)::text IS NULL OR e.entity_type = sqlc.narg(entity_type));

-- name: ListRoles :many
SELECT * FROM roles ORDER BY is_internal DESC, key;
