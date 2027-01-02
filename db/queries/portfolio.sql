/* =====================================================
   OPERACIONES CRUD & ACTIVOS
   ===================================================== */

-- name: UpsertActivo :exec
INSERT INTO activos_financieros (ticker, nombre, ratio_conversion, instrumento)
VALUES ($1, $2, $3, $4)
ON CONFLICT (ticker) DO NOTHING;

-- name: CreateOperationFull :one
INSERT INTO operations (user_id, ticker, instrumento, operation, precio, moneda_precio, cantidad, total_usd, total_ars, fecha)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;

-- name: GetOperationByID :one
SELECT id, user_id, ticker, instrumento, operation, precio, moneda_precio, cantidad, total_usd, total_ars, fecha, created_at
FROM operations
WHERE id = $1 AND user_id = $2;

-- name: UpdateOperacionFull :execrows
UPDATE operations
SET ticker = $3,
    instrumento = $4,
    operation = $5,
    precio = $6,
    moneda_precio = $7,
    cantidad = $8,
    total_usd = $9,
    total_ars = $10,
    fecha = $11
WHERE id = $1 AND user_id = $2;

-- name: GetAllOperationsByUser :many
SELECT o.id, o.ticker, a.nombre, a.sector, a.pais, a.ratio_conversion,
       o.instrumento, o.operation, o.precio, o.moneda_precio, o.cantidad, o.total_usd, o.total_ars, o.fecha
FROM operations o
JOIN activos_financieros a ON o.ticker = a.ticker
WHERE o.user_id = $1
ORDER BY o.fecha ASC, o.id ASC;

-- name: GetCriptoOperaciones :many
SELECT o.id, o.ticker, a.nombre, a.sector, a.pais, a.ratio_conversion,
       o.operation, o.cantidad, o.total_usd, o.total_ars, o.fecha
FROM operations o
JOIN activos_financieros a ON o.ticker = a.ticker
WHERE o.user_id = $1 AND o.instrumento = 'Criptomonedas'
ORDER BY o.fecha ASC, o.id ASC;

-- name: GetRentaFijaOperaciones :many
SELECT o.id, o.ticker, a.nombre, a.sector, a.pais, a.ratio_conversion,
       o.operation, o.precio, o.moneda_precio, o.cantidad, o.total_usd, o.total_ars, o.fecha
FROM operations o
JOIN activos_financieros a ON o.ticker = a.ticker
WHERE o.user_id = $1 AND o.instrumento = 'RentaFija'
ORDER BY o.fecha ASC, o.id ASC;

-- name: GetTickerSuggestions :many
SELECT a.ticker, a.nombre, a.instrumento, COUNT(o.id) AS uso_count
FROM activos_financieros a
LEFT JOIN operations o ON o.ticker = a.ticker AND o.user_id = $1
GROUP BY a.ticker, a.nombre, a.instrumento
ORDER BY COUNT(o.id) DESC, a.ticker ASC;


/* =====================================================
   STABLECOINS
   ===================================================== */

-- name: GetStablecoinsByUser :many
SELECT ticker, cantidad
FROM stablecoins
WHERE user_id = $1
ORDER BY ticker ASC;

-- name: UpsertStablecoin :exec
INSERT INTO stablecoins (user_id, ticker, cantidad)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, ticker)
DO UPDATE SET cantidad = EXCLUDED.cantidad;

-- name: DeleteStablecoin :execrows
DELETE FROM stablecoins
WHERE user_id = $1 AND ticker = $2;


/* =====================================================
   DEPÓSITOS
   ===================================================== */

-- name: GetDepositosByUser :many
SELECT id, fecha, monto_ars, monto_usd
FROM depositos
WHERE user_id = $1
ORDER BY fecha DESC, id DESC;

-- name: FilterDepositos :many
SELECT id, fecha, monto_ars, monto_usd, COUNT(*) OVER() AS total_count
FROM depositos
WHERE user_id = sqlc.arg('user_id')
  AND (sqlc.narg('fecha_desde')::timestamptz IS NULL OR fecha >= sqlc.narg('fecha_desde')::timestamptz)
  AND (sqlc.narg('fecha_hasta')::timestamptz IS NULL OR fecha < sqlc.narg('fecha_hasta')::timestamptz)
ORDER BY fecha DESC, id DESC
LIMIT sqlc.arg('limit_rows')::int OFFSET sqlc.arg('offset_rows')::int;

-- name: GetDepositosTotales :one
SELECT COALESCE(SUM(monto_ars), 0)::text AS total_ars,
       COALESCE(SUM(monto_usd), 0)::text AS total_usd,
       COUNT(*) AS total_count
FROM depositos
WHERE user_id = $1;

-- name: CreateDeposito :one
INSERT INTO depositos (user_id, fecha, monto_ars, monto_usd)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: DeleteDeposito :execrows
DELETE FROM depositos
WHERE id = $1 AND user_id = $2;


/* =====================================================
   RENTA FIJA Y CRONOGRAMA DE PAGOS
   ===================================================== */

-- name: GetRentaFijaMetaByUser :many
SELECT ticker, vencimiento, fecha_inicio, fecha_fin, frecuencia
FROM renta_fija
WHERE user_id = $1
ORDER BY ticker ASC;

-- name: UpsertRentaFijaMeta :exec
INSERT INTO renta_fija (user_id, ticker, vencimiento, fecha_inicio, fecha_fin, frecuencia)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, ticker)
DO UPDATE SET vencimiento = EXCLUDED.vencimiento,
              fecha_inicio = EXCLUDED.fecha_inicio,
              fecha_fin = EXCLUDED.fecha_fin,
              frecuencia = EXCLUDED.frecuencia;

-- name: GetPagosRentaFijaByUser :many
SELECT id, renta_fija_ticker, fecha, renta, amortizacion, moneda
FROM pagos_renta_fija
WHERE user_id = $1
ORDER BY fecha ASC, id ASC;

-- name: CreatePagoRentaFija :one
INSERT INTO pagos_renta_fija (user_id, renta_fija_ticker, fecha, renta, amortizacion, moneda)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: DeletePagoRentaFija :execrows
DELETE FROM pagos_renta_fija
WHERE id = $1 AND user_id = $2;


/* =====================================================
   EVOLUCIONES Y PERFIL DE USUARIO
   ===================================================== */

-- name: GetEvolucionesByUser :many
SELECT id, fecha, cartera_ars, cartera_usd
FROM evoluciones
WHERE user_id = $1
ORDER BY fecha ASC;

-- name: GetUserDashboardInfo :one
SELECT u.id, u.name, u.email, u.role, u.estado,
       u.liquidez_ars, u.liquidez_usd, u.avatar_url, u.created_at,
       (SELECT COUNT(*) FROM operations o WHERE o.user_id = u.id) AS total_operaciones,
       (SELECT COUNT(*) FROM depositos d WHERE d.user_id = u.id) AS total_depositos
FROM users u
WHERE u.id = $1;

-- name: GetUserPasswordHash :one
SELECT password
FROM users
WHERE id = $1;
