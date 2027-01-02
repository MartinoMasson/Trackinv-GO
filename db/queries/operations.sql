/* ===================== INSERT ===================== */

-- name: CreateOperation :exec
INSERT INTO operations ( user_id, ticker, instrumento, operation, precio, cantidad, total_usd, total_ars )
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);


-- name: CreateActivo :exec
INSERT INTO activos_financieros ( ticker, nombre, ratio_conversion, instrumento, sector, pais )
VALUES ($1, $2, $3, $4, $5, $6);


/* ===================== SELECT ===================== */

-- name: GetOperaciones :many
SELECT id, ticker, instrumento, operation, precio, cantidad, total_usd, total_ars, fecha, COUNT(*) OVER() AS total_count
FROM operations
WHERE user_id = $1
ORDER BY fecha DESC, id DESC
LIMIT $2 OFFSET $3;


-- name: FilterOperaciones :many
SELECT id, ticker, instrumento, operation, precio, moneda_precio, cantidad, total_usd, total_ars, fecha, COUNT(*) OVER() AS total_count
FROM operations
WHERE user_id = sqlc.arg('user_id')
  AND (sqlc.narg('fecha_desde')::timestamptz IS NULL OR fecha >= sqlc.narg('fecha_desde')::timestamptz)
  AND (sqlc.narg('fecha_hasta')::timestamptz IS NULL OR fecha < sqlc.narg('fecha_hasta')::timestamptz)
  AND (sqlc.narg('tipo')::text IS NULL OR operation = sqlc.narg('tipo')::text)
  AND (sqlc.narg('ticker')::text IS NULL OR ticker ILIKE '%' || sqlc.narg('ticker')::text || '%')
ORDER BY fecha DESC, id DESC
LIMIT sqlc.arg('limit_rows')::int OFFSET sqlc.arg('offset_rows')::int;


-- name: GetOperacionesByTipo :many
SELECT id, ticker, instrumento, operation, precio, cantidad, total_usd, total_ars, fecha, COUNT(*) OVER() AS total_count
FROM operations
WHERE user_id = $1
AND operation = $2
ORDER BY fecha DESC, id DESC
LIMIT $3 OFFSET $4;


-- name: GetOperacionesByInstrumento :many
SELECT id, ticker, instrumento, operation, precio, cantidad, total_usd, total_ars, fecha, COUNT(*) OVER() AS total_count
FROM operations
WHERE user_id = $1
AND instrumento = $2
ORDER BY fecha DESC, id DESC
LIMIT $3 OFFSET $4;


-- name: GetOperacionesByTicker :many
SELECT id, ticker, instrumento, operation, precio, cantidad, total_usd, total_ars, fecha, COUNT(*) OVER() AS total_count
FROM operations
WHERE user_id = $1
AND ticker = $2
ORDER BY fecha DESC, id DESC
LIMIT $3 OFFSET $4;


/* ===================== UPDATE ===================== */

-- name: UpdateOperacion :execrows
UPDATE operations
SET ticker = $3, instrumento = $4, operation = $5, precio = $6, cantidad = $7, total_usd = $8, total_ars = $9
WHERE id = $1
AND user_id = $2;


/* ===================== DELETE ===================== */

-- name: DeleteOperacion :execrows
DELETE FROM operations
WHERE id = $1
AND user_id = $2;


/* =====================================================
   ACCIONES / CEDEARS
   ===================================================== */

-- name: GetAccionesOperaciones :many
SELECT o.id, o.ticker, a.nombre, a.sector, a.pais, a.ratio_conversion,
    o.operation, o.cantidad, o.total_usd, o.total_ars, o.fecha
FROM operations o
JOIN activos_financieros a ON o.ticker = a.ticker
WHERE o.user_id = $1 AND o.instrumento = 'Acciones'
ORDER BY o.fecha ASC, o.id ASC;


-- name: GetAcciones :many
SELECT o.ticker, a.nombre, a.sector, a.pais, a.ratio_conversion,
    MAX(o.fecha) AS ultima_operacion,
    SUM(
        CASE
            WHEN o.operation = 'Compra' THEN o.cantidad
            WHEN o.operation = 'Venta' THEN -o.cantidad
            ELSE 0
        END
    ) AS cantidad,
    SUM(
        CASE
            WHEN o.operation = 'Compra' THEN o.total_usd
            WHEN o.operation = 'Venta' THEN -o.total_usd
            ELSE 0
        END
    ) AS flujo_neto_usd,
    SUM(
        CASE
            WHEN o.operation = 'Compra' THEN o.total_ars
            WHEN o.operation = 'Venta' THEN -o.total_ars
            ELSE 0
        END
    ) AS flujo_neto_ars,
    COUNT(*) OVER() AS total_count
FROM operations o
JOIN activos_financieros a ON o.ticker = a.ticker
WHERE o.user_id = $1 AND o.instrumento = 'Acciones'
GROUP BY o.ticker, a.nombre, a.sector, a.pais, a.ratio_conversion
HAVING SUM(
    CASE
        WHEN o.operation = 'Compra' THEN o.cantidad
        WHEN o.operation = 'Venta' THEN -o.cantidad
        ELSE 0
    END
) > 0
ORDER BY cantidad DESC, o.ticker ASC
LIMIT $2 OFFSET $3;


/* =====================================================
   CRIPTOMONEDAS
   ===================================================== */

-- name: GetCripto :many
SELECT o.ticker, a.nombre,
    MAX(o.fecha) AS ultima_operacion,
    SUM(
        CASE
            WHEN o.operation = 'Compra' THEN o.cantidad
            WHEN o.operation = 'Venta' THEN -o.cantidad
            ELSE 0
        END
    ) AS cantidad,
    SUM(
        CASE
            WHEN o.operation = 'Compra' THEN o.total_usd
            WHEN o.operation = 'Venta' THEN -o.total_usd
            ELSE 0
        END
    ) AS flujo_neto_usd,
    SUM(
        CASE
            WHEN o.operation = 'Compra' THEN o.total_ars
            WHEN o.operation = 'Venta' THEN -o.total_ars
            ELSE 0
        END
    ) AS flujo_neto_ars,
    COUNT(*) OVER() AS total_count
FROM operations o
JOIN activos_financieros a ON o.ticker = a.ticker
WHERE o.user_id = $1 AND o.instrumento = 'Criptomonedas'
GROUP BY o.ticker, a.nombre
HAVING SUM(
    CASE
        WHEN o.operation = 'Compra' THEN o.cantidad
        WHEN o.operation = 'Venta' THEN -o.cantidad
        ELSE 0
    END
) > 0
ORDER BY cantidad DESC, o.ticker ASC
LIMIT $2 OFFSET $3;