-- name: CreateVerifyEmail :one
INSERT INTO verify_emails (
  username,
  email,
  secret_code
) VALUES (
  $1, $2, $3
) RETURNING *;


-- name: UpdateVerifyEmail :one
UPDATE verify_emails
SET
    is_used = TRUE
WHERE
    verify_emails.id = @id
    AND verify_emails.secret_code = @secret_code
    AND verify_emails.is_used = FALSE
    AND verify_emails.expired_at > now()
    AND verify_emails.id = (
        SELECT max(v.id)
        FROM verify_emails v
        WHERE v.username = verify_emails.username
    )
RETURNING *;


-- name: HasRecentVerifyEmail :one
SELECT EXISTS (
  SELECT 1 FROM verify_emails
  WHERE username = $1 AND email = $2
    AND created_at > now() - interval '1 minute'
);