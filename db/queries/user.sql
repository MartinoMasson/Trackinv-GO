/* INSERT */
-- name: CreateUser :one
INSERT INTO users (email, password, name, verification_token, verification_expira)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, role, name;

-- name: CreateAdmin :exec
INSERT INTO users (email, password, name, role, email_verified)
VALUES ($1, $2, $3, 'ADMIN', true);

-- name: CreateUserForGoogle :one
INSERT INTO users (google_id, email, name, email_verified)
VALUES ($1, $2, $3, true)
RETURNING id, role, name;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3);


/* SELECT */
-- name: GetUserForAuth :one
SELECT id, role, name, password, email_verified, verification_expira, estado, intentos_fallidos, bloqueado_hasta
FROM users
WHERE email = $1;

-- name: AuthUserGoogle :one
SELECT id, role, name, estado
FROM users
WHERE google_id = $1;

-- name: GetUsers :many
SELECT u.id, u.role, u.name, u.email, u.email_verified, p.nombre AS plan_nombre, s.estado AS suscripcion_estado
FROM users u
LEFT JOIN LATERAL (
    SELECT s.plan_id, s.estado
    FROM subscriptions s
    WHERE s.user_id = u.id
      AND s.estado IN ('ACTIVA', 'PRUEBA')
      AND (s.fecha_fin IS NULL OR s.fecha_fin > CURRENT_TIMESTAMP)
    ORDER BY s.fecha_inicio DESC
    LIMIT 1
) s ON TRUE
LEFT JOIN plans p ON s.plan_id = p.id
WHERE u.id != $1
ORDER BY u.id;

-- name: GetUserWithPlan :one
SELECT u.id, u.role, u.name, u.email, u.email_verified, p.nombre AS plan_nombre, s.estado AS suscripcion_estado, s.fecha_inicio, s.fecha_fin
FROM users u
LEFT JOIN LATERAL (
    SELECT s.plan_id, s.estado, s.fecha_inicio, s.fecha_fin
    FROM subscriptions s
    WHERE s.user_id = u.id
      AND s.estado IN ('ACTIVA', 'PRUEBA')
      AND (s.fecha_fin IS NULL OR s.fecha_fin > CURRENT_TIMESTAMP)
    ORDER BY s.fecha_inicio DESC
    LIMIT 1
) s ON TRUE
LEFT JOIN plans p ON s.plan_id = p.id
WHERE u.id = $1;

-- name: GetUserByEmail :one
SELECT id, role, name, email, google_id, email_verified, estado
FROM users
WHERE email = $1;

-- name: GetSessionUser :one
SELECT u.id, u.role, u.name, u.email, u.estado
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > CURRENT_TIMESTAMP;

/* UPDATE */

-- name: VerifyUserEmail :one
UPDATE users SET email_verified = true,
                 verification_token = NULL,
                 verification_expira = NULL,
                 updated_at = CURRENT_TIMESTAMP
    WHERE verification_token = $1 AND verification_expira > CURRENT_TIMESTAMP
    RETURNING id, role, name;

-- name: UpdateVerificationToken :execrows
UPDATE users SET verification_token = $2,
                 verification_expira = $3,
                 updated_at = CURRENT_TIMESTAMP
    WHERE email = $1 AND email_verified = false;

-- name: RegisterFailedLogin :one
UPDATE users
SET intentos_fallidos = CASE
        WHEN intentos_fallidos + 1 >= 8 THEN 0
        ELSE intentos_fallidos + 1 END,
    bloqueado_hasta = CASE
        WHEN intentos_fallidos + 1 >= 8 THEN CURRENT_TIMESTAMP + INTERVAL '10 hours'
        WHEN intentos_fallidos + 1 = 3 THEN CURRENT_TIMESTAMP + INTERVAL '3 hours'
        ELSE bloqueado_hasta
    END,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND (bloqueado_hasta IS NULL OR bloqueado_hasta <= CURRENT_TIMESTAMP)
RETURNING intentos_fallidos, bloqueado_hasta;

-- name: ResetFailedLogin :exec
UPDATE users SET intentos_fallidos = 0,
                 bloqueado_hasta = NULL,
                 updated_at = CURRENT_TIMESTAMP
    WHERE id = $1;

-- name: LinkGoogleAccount :one
UPDATE users
SET google_id = $2,
    email_verified = true,
    updated_at = CURRENT_TIMESTAMP
    WHERE id = $1
    RETURNING id, role, name;

-- name: UpdateUserProfile :one
UPDATE users
SET name = $2,
    avatar_url = $3,
    updated_at = CURRENT_TIMESTAMP
    WHERE id = $1
    RETURNING id, name, avatar_url, updated_at;

-- name: UpdateUserPassword :execrows
UPDATE users SET password = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateUserEstado :execrows
UPDATE users SET estado = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateUserLiquidez :one
UPDATE users SET liquidez_ars = $2, liquidez_usd = $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 RETURNING liquidez_ars, liquidez_usd;

/* DELETE */
-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= CURRENT_TIMESTAMP;