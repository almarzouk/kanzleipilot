-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(@email) LIMIT 1;

-- name: GetUser :one
SELECT * FROM users WHERE id = @id;

-- name: GetUserInFirm :one
SELECT * FROM users WHERE id = @id AND firm_id = @firm_id;

-- name: TouchLogin :exec
UPDATE users SET last_login_at = now() WHERE id = @id;

-- name: InsertLoginAttempt :exec
INSERT INTO login_attempts (email, ip, success) VALUES (lower(@email), @ip, @success);

-- name: CountRecentFailedLogins :one
SELECT count(*) FROM login_attempts
WHERE lower(email) = lower(@email) AND success = false AND created_at > now() - make_interval(mins => @minutes::int);

-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at, user_agent)
VALUES (@user_id, @family_id, @token_hash, @expires_at, @user_agent);

-- name: GetRefreshToken :one
SELECT * FROM refresh_tokens WHERE token_hash = @token_hash;

-- name: MarkRefreshTokenUsed :execrows
UPDATE refresh_tokens SET used_at = now() WHERE id = @id AND used_at IS NULL AND revoked_at IS NULL;

-- name: RevokeTokenFamily :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE family_id = @family_id AND revoked_at IS NULL;

-- name: RevokeUserTokens :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = @user_id AND revoked_at IS NULL;

-- name: DeleteExpiredRefreshTokens :exec
DELETE FROM refresh_tokens WHERE expires_at < now() - interval '1 day';

-- name: GetClientIDForUser :one
SELECT client_id FROM client_users WHERE user_id = @user_id;

-- name: UpdateOwnProfile :one
UPDATE users SET first_name = @first_name, last_name = @last_name, phone = @phone, locale = @locale, updated_at = now()
WHERE id = @id RETURNING *;

-- name: UpdatePassword :exec
UPDATE users SET password_hash = @password_hash, updated_at = now() WHERE id = @id;

-- name: GetDemoUser :one
SELECT * FROM users WHERE is_demo AND is_active AND role = @role ORDER BY created_at LIMIT 1;
